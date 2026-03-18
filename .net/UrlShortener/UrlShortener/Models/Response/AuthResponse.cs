namespace UrlShortener.Models.Response
{
    public class AuthResponse
    {
        public string AccessToken { get; set; } = string.Empty;
        public string RefreshToken { get; set; } = string.Empty;  // raw token sent to client
        public string AccessTokenExpiresAt { get; set; }
        public string RefreshTokenExpiresAt { get; set; }
    }
}
