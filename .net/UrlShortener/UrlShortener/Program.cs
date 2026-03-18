
using Serilog;
using UrlShortener.Configurations;
using UrlShortener.Middleware.Extensions;

Log.Logger = new LoggerConfiguration()
    .ReadFrom.Configuration(new ConfigurationBuilder()
        .AddJsonFile("appsettings.json")
        .Build())
    .CreateLogger();
try
{
    var builder = WebApplication.CreateBuilder(args);

    builder.Services.Configure<UrlShortenerOptions>(
        builder.Configuration.GetSection(UrlShortenerOptions.SectionName));

    // Database
    builder.Services.AddDatabase(builder.Configuration);

    // JWT — validate and register
    var jwtSettings = builder.Configuration.GetValidatedJwtSettings();
    builder.Services.Configure<JwtSettings>(
        builder.Configuration.GetSection(JwtSettings.SectionName));

    // Middleware extensions
    builder.Services.AddJwtAuthentication(jwtSettings);
    builder.Services.AddApplicationServices(builder.Configuration);
    builder.Services.AddAppLogger();

    builder.Services.AddEndpointsApiExplorer();
    builder.Services.AddSwaggerWithJwt();

    var app = builder.Build();

    // Middleware pipeline — order matters
    app.UseGlobalExceptionHandling();   // outermost, catches everything
    app.UseRequestLogging();            // logs every request

    if (app.Environment.IsDevelopment())
        app.UseSwaggerWithUI();

    app.UseHttpsRedirection();
    app.UseAuthentication();
    app.UseAuthorization();
    app.MapControllers();
    app.Run();
}
catch (Exception ex)
{
    Log.Fatal(ex, "Application terminated unexpectedly");
}
finally
{
    Log.CloseAndFlush();
}

