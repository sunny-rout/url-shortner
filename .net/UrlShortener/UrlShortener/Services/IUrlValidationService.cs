using UrlShortener.Models;
using UrlShortener.Models.Requests;

namespace UrlShortener.Services
{
    public interface IUrlValidationService
    {
        bool IsValidUrl(string url);
        bool IsValidAlias(string alias);
        ValidationResult Validate(ShortenUrlRequest request);
    }
}
