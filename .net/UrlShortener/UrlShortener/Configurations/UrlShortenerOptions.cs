namespace UrlShortener.Configurations
{
    public class UrlShortenerOptions
    {
        public const string SectionName = "UrlShortener";

        public int DefaultExpiryDays { get; set; } = 30;
        public int ShortCodeLength { get; set; } = 7;
        public int MaxCustomAliasLength { get; set; } = 50;
        public string AllowedAliasPattern { get; set; } = @"^[a-zA-Z0-9\-_]+$";
    }
}
