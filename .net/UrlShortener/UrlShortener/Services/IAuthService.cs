using Microsoft.AspNetCore.Identity.Data;
using UrlShortener.Common;
using UrlShortener.Models.Requests;
using UrlShortener.Models.Response;

namespace UrlShortener.Services
{
    public interface IAuthService
    {
        Task<Result<AuthResponse>> RegisterAsync(AuthRequest request);
        Task<Result<AuthResponse>> LoginAsync(AuthRequest request);
        Task<Result<AuthResponse>> RefreshAsync(RefreshTokenRequest request);
        Task<Result<bool>> RevokeAsync(RefreshTokenRequest request);
    }
}
