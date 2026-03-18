using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Options;
using UrlShortener.Common;
using UrlShortener.Configurations;
using UrlShortener.Data;
using UrlShortener.Models;
using UrlShortener.Models.Requests;
using UrlShortener.Models.Response;

namespace UrlShortener.Services
{
    public class AuthService : IAuthService
    {
        private readonly AppDbContext _db;
        private readonly ITokenService _tokenService;
        private readonly IPasswordService _passwordService;
        private readonly JwtSettings _jwtSettings;
        private readonly IAppLogger<AuthService> _logger;

        public AuthService(
            AppDbContext db,
            ITokenService tokenService,
            IPasswordService passwordService,
            IOptions<JwtSettings> jwtSettings,
            IAppLogger<AuthService> logger)
        {
            _db = db;
            _tokenService = tokenService;
            _passwordService = passwordService;
            _jwtSettings = jwtSettings.Value;
            _logger = logger;
        }

        public async Task<Result<AuthResponse>> RegisterAsync(AuthRequest request)
        {
            _logger.LogInformation("Register attempt for email {Email}", request.Email);

            var exists = await _db.Users.AnyAsync(u => u.Email == request.Email);
            if (exists)
            {
                _logger.LogWarning("Registration failed — email already exists {Email}", request.Email);
                return Result<AuthResponse>.Failure(
                    "Email is already registered.", ResultErrorType.Conflict);
            }

            var user = new User
            {
                Email = request.Email.ToLower().Trim(),
                PasswordHash = _passwordService.Hash(request.Password)
            };

            _db.Users.Add(user);
            await _db.SaveChangesAsync();

            _logger.LogInformation("User registered successfully with ID {UserId}", user.Id);
            return Result<AuthResponse>.Success(await BuildAuthResponseAsync(user));
        }

        public async Task<Result<AuthResponse>> LoginAsync(AuthRequest request)
        {
            _logger.LogInformation("Login attempt for email {Email}", request.Email);
            var user = await _db.Users
                .FirstOrDefaultAsync(u => u.Email == request.Email.ToLower().Trim());

            if (user is null || !_passwordService.Verify(request.Password, user.PasswordHash))
            {
                _logger.LogWarning("Login failed — invalid credentials for {Email}", request.Email);
                return Result<AuthResponse>.Failure(
                    "Invalid email or password.", ResultErrorType.Unauthorized);
            }

            _logger.LogInformation("User {UserId} logged in successfully", user.Id);
            return Result<AuthResponse>.Success(await BuildAuthResponseAsync(user));
        }

        public async Task<Result<AuthResponse>> RefreshAsync(RefreshTokenRequest request)
        {
            _logger.LogInformation("Refresh token attempt");

            var tokenHash = _tokenService.HashToken(request.RefreshToken);

            var storedToken = await _db.RefreshTokens
                .Include(rt => rt.User)
                .FirstOrDefaultAsync(rt => rt.TokenHash == tokenHash);

            if (storedToken is null)
            {
                _logger.LogWarning("Refresh failed — token not found");
                return Result<AuthResponse>.Failure(
                    "Invalid refresh token.", ResultErrorType.Unauthorized);
            }

            if (storedToken.ExpiresAt < DateTime.UtcNow)
            {
                _logger.LogWarning("Refresh failed — token expired for user {UserId}",
                    storedToken.UserId);
                _db.RefreshTokens.Remove(storedToken);
                await _db.SaveChangesAsync();
                return Result<AuthResponse>.Failure(
                    "Refresh token has expired. Please log in again.",
                    ResultErrorType.Unauthorized);
            }

            _db.RefreshTokens.Remove(storedToken);
            _logger.LogInformation("Token refreshed successfully for user {UserId}",
                storedToken.UserId);

            return Result<AuthResponse>.Success(await BuildAuthResponseAsync(storedToken.User));
        }

        public async Task<Result<bool>> RevokeAsync(RefreshTokenRequest request)
        {
            _logger.LogInformation("Revoke token attempt");

            var tokenHash = _tokenService.HashToken(request.RefreshToken);

            var storedToken = await _db.RefreshTokens
                .FirstOrDefaultAsync(rt => rt.TokenHash == tokenHash);

            if (storedToken is null)
            {
                _logger.LogWarning("Revoke — token not found, already revoked");
                return Result<bool>.Success(true);
            }

            _db.RefreshTokens.Remove(storedToken);
            await _db.SaveChangesAsync();

            _logger.LogInformation("Token revoked successfully for user {UserId}",
                storedToken.UserId);

            return Result<bool>.Success(true);
        }

        private async Task<AuthResponse> BuildAuthResponseAsync(User user)
        {
            var rawRefreshToken = _tokenService.GenerateRefreshToken();
            var refreshTokenExpiry = DateTime.UtcNow.AddDays(_jwtSettings.RefreshTokenExpiryDays);

            _db.RefreshTokens.Add(new RefreshToken
            {
                UserId = user.Id,
                TokenHash = _tokenService.HashToken(rawRefreshToken),
                ExpiresAt = refreshTokenExpiry
            });

            await _db.SaveChangesAsync();

            return new AuthResponse
            {
                AccessToken = _tokenService.GenerateAccessToken(user),
                RefreshToken = rawRefreshToken,
                AccessTokenExpiresAt = DateTime.UtcNow.AddMinutes(_jwtSettings.ExpiryMinutes).ToString(),
                RefreshTokenExpiresAt = refreshTokenExpiry.ToString()
            };
        }
    }
}
