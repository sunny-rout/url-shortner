using UrlShortener.Configurations;
using UrlShortener.Services;

namespace UrlShortener.Middleware.Extensions
{
    public static class ApplicationServicesExtensions
    {
        public static IServiceCollection AddApplicationServices(
        this IServiceCollection services,
        IConfiguration configuration)
        {
            // Options
            services.Configure<UrlShortenerOptions>(
                configuration.GetSection(UrlShortenerOptions.SectionName));

            // Services
            services.AddScoped<IAuthService, AuthService>();
            services.AddScoped<IPasswordService, PasswordService>();
            services.AddScoped<IUrlShortenerService, UrlShortenerService>();
            services.AddScoped<IUrlValidationService, UrlValidationService>();
            services.AddSingleton<ITokenService, TokenService>();
            services.AddSingleton<IShortCodeGenerator, ShortCodeGenerator>();

            return services;
        }
    }
}
