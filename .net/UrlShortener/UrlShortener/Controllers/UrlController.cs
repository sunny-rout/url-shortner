using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Mvc;
using UrlShortener.Common;
using UrlShortener.Controllers.Base;
using UrlShortener.Models.Requests;
using UrlShortener.Models.Response;
using UrlShortener.Services;

namespace UrlShortener.Controllers
{
    [Authorize]
    [Route("api")]
    public class UrlController : BaseController
    {
        private readonly IUrlShortenerService _urlService;
        private readonly IUrlValidationService _validator;

        public UrlController(IUrlShortenerService service, IUrlValidationService validator)
        {
            _urlService = service;
            _validator = validator;
        }

        // POST /api/shorten  { "url": "https://example.com/long-path" }
        [HttpPost("shorten")]
        public async Task<ActionResult<ApiResponse<ShortenUrlResponse>>> Shorten(
         [FromBody] ShortenUrlRequest request)
        {
            var validation = _validator.Validate(request);
            if (!validation.IsValid)
                return HandleResult(Result<ShortenUrlResponse>.Failure(
                    validation.ErrorMessage!, ResultErrorType.Validation));

            var result = await _urlService.CreateAsync(request);
            if (!result.IsSuccess)
                return HandleResult(Result<ShortenUrlResponse>.Failure(
                    result.Error!, result.ErrorType));

            var shortUrl = $"{Request.Scheme}://{Request.Host}/{result.Value!.ShortCode}";

            return HandleResult(Result<ShortenUrlResponse>.Success(new ShortenUrlResponse
            {
                ShortUrl = shortUrl,
                ShortCode = result.Value.ShortCode,
                CustomAlias = result.Value.CustomAlias,
                ExpiresAt = result.Value.ExpiresAt!.Value.ToString(),
                CreatedAt = result.Value.CreatedAt.ToString()
            }));
        }

        // GET /api/stats/{code}
        [HttpGet("stats/{code}")]
        public async Task<ActionResult<ApiResponse<UrlStatsResponse>>> Stats(string code)
        {
            var result = await _urlService.GetByCodeAsync(code);
            if (!result.IsSuccess)
                return HandleResult(Result<UrlStatsResponse>.Failure(
                    result.Error!, result.ErrorType));

            return HandleResult(Result<UrlStatsResponse>.Success(new UrlStatsResponse
            {
                OriginalUrl = result.Value!.OriginalUrl,
                ShortCode = result.Value.ShortCode,
                CustomAlias = result.Value.CustomAlias,
                ClickCount = result.Value.ClickCount,
                ExpiresAt = result.Value.ExpiresAt!.Value.ToString(),
                CreatedAt = result.Value.CreatedAt.ToString()
            }));
        }
    }
}

public record ShortenRequest(string Url);
