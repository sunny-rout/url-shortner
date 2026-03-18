using Microsoft.Extensions.Options;
using System.Text.RegularExpressions;
using UrlShortener.Configurations;
using UrlShortener.Models;
using UrlShortener.Models.Requests;

namespace UrlShortener.Services
{
    public class UrlValidationService : IUrlValidationService
    {
        private readonly UrlShortenerOptions _options;

        public UrlValidationService(IOptions<UrlShortenerOptions> options)
            => _options = options.Value;

        public bool IsValidUrl(string url) =>
            Uri.TryCreate(url, UriKind.Absolute, out var uri)
            && (uri.Scheme == Uri.UriSchemeHttp || uri.Scheme == Uri.UriSchemeHttps);

        public bool IsValidAlias(string alias) =>
            !string.IsNullOrWhiteSpace(alias)
            && alias.Length <= _options.MaxCustomAliasLength
            && Regex.IsMatch(alias, _options.AllowedAliasPattern);

        public ValidationResult Validate(ShortenUrlRequest request)
        {
            if (!IsValidUrl(request.Url))
                return ValidationResult.Fail("Invalid URL. Must be a valid HTTP or HTTPS URL.");

            if (request.GetCustomAlias() is not null && !IsValidAlias(request.GetCustomAlias()))
                return ValidationResult.Fail(
                    $"Alias must be {_options.MaxCustomAliasLength} characters or fewer and contain only letters, numbers, hyphens, and underscores.");

            if (!string.IsNullOrWhiteSpace(request.ExpiresAt))
            {
                if (!DateTime.TryParse(request.ExpiresAt, out var parsed))
                    return ValidationResult.Fail("ExpiresAt is not a valid date.");

                if (parsed <= DateTime.UtcNow)
                    return ValidationResult.Fail("ExpiresAt must be a future date.");
            }

            return ValidationResult.Ok();
        }
    }
}
