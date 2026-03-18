using UrlShortener.Common;
using UrlShortener.Models;
using UrlShortener.Models.Requests;

namespace UrlShortener.Services
{
    public interface IUrlShortenerService
    {
        Task<Result<ShortenedUrl>> CreateAsync(ShortenUrlRequest request);
        Task<Result<ShortenedUrl>> GetByCodeAsync(string code);
        Task<Result<bool>> IncrementClickAsync(string code);
    }
}
