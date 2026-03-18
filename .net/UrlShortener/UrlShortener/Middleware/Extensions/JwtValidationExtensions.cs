using UrlShortener.Configurations;

namespace UrlShortener.Middleware.Extensions
{
    public static class JwtValidationExtensions
    {
        public static JwtSettings GetValidatedJwtSettings(this IConfiguration configuration)
        {
            var jwtSettings = configuration
                .GetSection(JwtSettings.SectionName)
                .Get<JwtSettings>();

            if (jwtSettings is null || string.IsNullOrWhiteSpace(jwtSettings.SecretKey))
                throw new InvalidOperationException(
                    "JwtSettings:SecretKey is missing or empty in appsettings.json.");

            if (jwtSettings.SecretKey.Length < 32)
                throw new InvalidOperationException(
                    "JwtSettings:SecretKey must be at least 32 characters long.");

            return jwtSettings;
        }
    }
}
