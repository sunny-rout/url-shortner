using Microsoft.AspNetCore.Mvc;
using UrlShortener.Controllers.Base;
using UrlShortener.Services;

namespace UrlShortener.Controllers
{
    [ApiController]
    public class RedirectController : BaseController
    {
        private readonly IUrlShortenerService _urlService;

        public RedirectController(IUrlShortenerService service) => _urlService = service;

        // GET /{code}  — the actual redirect
        [HttpGet("{code}")]
        public async Task<IActionResult> RedirectTo(string code)
        {
            var result = await _urlService.GetByCodeAsync(code);

            if (!result.IsSuccess)
                return NotFound("Short URL not found.");

            if (result.Value!.ExpiresAt.HasValue &&
                result.Value.ExpiresAt.Value < DateTime.UtcNow)
                return StatusCode(410, "This link has expired.");

            await _urlService.IncrementClickAsync(code);
            return Redirect(result.Value.OriginalUrl);
        }
    }
}
