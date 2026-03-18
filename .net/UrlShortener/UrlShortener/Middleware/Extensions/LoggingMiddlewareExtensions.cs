using UrlShortener.Services;

namespace UrlShortener.Middleware.Extensions
{
    public static class LoggingMiddlewareExtensions
    {
        public static IServiceCollection AddAppLogger(this IServiceCollection services)
        {
            services.AddTransient(typeof(IAppLogger<>), typeof(AppLogger<>));
            return services;
        }

        public static WebApplication UseRequestLogging(this WebApplication app)
        {
            app.UseMiddleware<RequestLoggingMiddleware>();
            return app;
        }

        public static WebApplication UseGlobalExceptionHandling(this WebApplication app)
        {
            app.UseMiddleware<GlobalExceptionMiddleware>();
            return app;
        }
    }
}
