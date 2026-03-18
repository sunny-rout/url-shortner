namespace UrlShortener.Models.Response
{
    public class ShortenUrlResponse
    {
        public string ShortUrl { get; set; } = string.Empty;
        public string ShortCode { get; set; } = string.Empty;
        public string? CustomAlias { get; set; }
        public string ExpiresAt { get; set; }
        public string CreatedAt { get; set; }
    }
}
