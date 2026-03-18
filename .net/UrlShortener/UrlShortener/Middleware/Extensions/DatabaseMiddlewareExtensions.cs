using Microsoft.EntityFrameworkCore;
using UrlShortener.Data;

namespace UrlShortener.Middleware.Extensions
{
    public static class DatabaseMiddlewareExtensions
    {
        public static IServiceCollection AddDatabase(
        this IServiceCollection services,
        IConfiguration configuration)
        {
            services.AddDbContext<AppDbContext>(options =>
                options.UseNpgsql(configuration.GetConnectionString("DefaultConnection")));

            return services;
        }

        public static WebApplication EnsureDatabaseExists(this WebApplication app)
        {
            using var scope = app.Services.CreateScope();
            var db = scope.ServiceProvider.GetRequiredService<AppDbContext>();
            var logger = scope.ServiceProvider.GetRequiredService<ILogger<AppDbContext>>();

            var created = db.Database.EnsureCreated();
            logger.LogInformation(created
                ? "Database was created."
                : "Database already exists.");

            return app;
        }
    }
}
