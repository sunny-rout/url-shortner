namespace UrlShortener.Models.Response
{
    public class UrlStatsResponse
    {
        public string OriginalUrl { get; set; } = string.Empty;
        public string ShortCode { get; set; } = string.Empty;
        public string? CustomAlias { get; set; }
        public long ClickCount { get; set; }
        public string ExpiresAt { get; set; }
        public string CreatedAt { get; set; }
    }
}
