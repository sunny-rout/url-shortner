using System.ComponentModel.DataAnnotations;
using System.ComponentModel.DataAnnotations.Schema;

namespace UrlShortener.Models
{
    [Table("urls")]
    public class ShortenedUrl
    {
        [Column("id")]
        public long Id { get; set; }

        [Column("short_code")]
        [MaxLength(10)]
        public string ShortCode { get; set; } = string.Empty;

        [Column("original_url")]
        public string OriginalUrl { get; set; } = string.Empty;

        [Column("custom_alias")]
        [MaxLength(50)]
        public string? CustomAlias { get; set; }        // nullable

        [Column("expires_at")]
        public DateTime? ExpiresAt { get; set; }        // nullable

        [Column("click_count")]
        public long ClickCount { get; set; } = 0;

        [Column("created_at")]
        public DateTime CreatedAt { get; set; } = DateTime.UtcNow;
    }
}
