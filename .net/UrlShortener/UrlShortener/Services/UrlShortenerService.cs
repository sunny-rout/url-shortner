using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Options;
using UrlShortener.Common;
using UrlShortener.Configurations;
using UrlShortener.Data;
using UrlShortener.Models;
using UrlShortener.Models.Requests;

namespace UrlShortener.Services
{
    public class UrlShortenerService : IUrlShortenerService
    {
        private readonly AppDbContext _db;
        private readonly IShortCodeGenerator _codeGenerator;
        private readonly UrlShortenerOptions _options;
        private readonly IAppLogger<UrlShortenerService> _logger;

        private const string Chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789";

        public UrlShortenerService(
            AppDbContext db,
            IShortCodeGenerator codeGenerator,
            IOptions<UrlShortenerOptions> options,
            IAppLogger<UrlShortenerService> logger)
        {
            _db = db;
            _codeGenerator = codeGenerator;
            _options = options.Value;
            _logger = logger;
        }

        public async Task<Result<ShortenedUrl>> CreateAsync(ShortenUrlRequest request)
        {
            _logger.LogInformation("Creating short URL for {OriginalUrl}", request.Url);
            if (request.GetCustomAlias() is not null)
            {
                var aliasAvailable = await IsAliasAvailableAsync(request.GetCustomAlias()!);
                if (!aliasAvailable)
                {
                    _logger.LogWarning("Alias already taken {Alias}", request.GetCustomAlias());
                    return Result<ShortenedUrl>.Failure(
                        $"Alias '{request.GetCustomAlias()}' is already taken.",
                        ResultErrorType.Conflict);
                }
            }
            else
            {
                var existing = await _db.ShortenedUrls
                    .FirstOrDefaultAsync(u =>
                        u.OriginalUrl == request.Url && u.CustomAlias == null);

                if (existing is not null)
                {
                    _logger.LogInformation("Returning existing short URL {ShortCode}",
                        existing.ShortCode);
                    return Result<ShortenedUrl>.Success(existing);
                }
            }

            var entry = new ShortenedUrl
            {
                OriginalUrl = request.Url,
                ShortCode = request.GetCustomAlias() ?? await GenerateUniqueCodeAsync(),
                CustomAlias = request.GetCustomAlias(),
                ExpiresAt = request.GetExpiresAt() ?? DateTime.UtcNow.AddDays(_options.DefaultExpiryDays)
            };

            _db.ShortenedUrls.Add(entry);
            await _db.SaveChangesAsync();

            _logger.LogInformation("Short URL created {ShortCode} for {OriginalUrl}",
                entry.ShortCode, entry.OriginalUrl);

            return Result<ShortenedUrl>.Success(entry);
        }

        public async Task<Result<ShortenedUrl>> GetByCodeAsync(string code)
        {
            _logger.LogDebug("Looking up short code {ShortCode}", code);

            var entry = await _db.ShortenedUrls
                .FirstOrDefaultAsync(u => u.ShortCode == code);

            if (entry is null)
            {
                _logger.LogWarning("Short code not found {ShortCode}", code);
                return Result<ShortenedUrl>.Failure(
                    "Short URL not found.", ResultErrorType.NotFound);
            }
        }

        public async Task<Result<bool>> IncrementClickAsync(string code)
        {
            var entry = await _db.ShortenedUrls
                .FirstOrDefaultAsync(u => u.ShortCode == code);

            if (entry is null)
                return Result<bool>.Failure("Short URL not found.", ResultErrorType.NotFound);

            entry.ClickCount++;
            await _db.SaveChangesAsync();

            _logger.LogDebug("Click count incremented for {ShortCode}", code);
            return Result<bool>.Success(true);
        }

        private async Task<bool> IsAliasAvailableAsync(string alias) =>
            !await _db.ShortenedUrls
                .AnyAsync(u => u.CustomAlias == alias || u.ShortCode == alias);

        private async Task<string> GenerateUniqueCodeAsync()
        {
            string code;
            do { code = _codeGenerator.Generate(_options.ShortCodeLength); }
            while (await _db.ShortenedUrls.AnyAsync(u => u.ShortCode == code));
            return code;
        }
    }
}
