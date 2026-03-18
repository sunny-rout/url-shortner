namespace UrlShortener.Models.Requests
{
    public record ShortenUrlRequest
    {
        public string Url { get; init; } = string.Empty;

        public string? CustomAlias { get; init; }

        public string? ExpiresAt { get; init; }


        // Helpers used by the service layer
        public string? GetCustomAlias() =>
            string.IsNullOrWhiteSpace(CustomAlias) ? null : CustomAlias;

        public DateTime? GetExpiresAt() =>
            DateTime.TryParse(ExpiresAt, out var parsed) ? parsed : null;
    }
}
