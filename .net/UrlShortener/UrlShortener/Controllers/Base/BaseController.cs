using Microsoft.AspNetCore.Mvc;
using UrlShortener.Common;

namespace UrlShortener.Controllers.Base;

[ApiController]
public class BaseController : ControllerBase
{
    protected ActionResult<ApiResponse<T>> HandleResult<T>(Result<T> result)
    {
        if (result.IsSuccess)
            return Ok(ApiResponse<T>.Ok(result.Value!));

        return result.ErrorType switch
        {
            ResultErrorType.NotFound => NotFound(ApiResponse<T>.Fail(result.Error!, 404)),
            ResultErrorType.Conflict => Conflict(ApiResponse<T>.Fail(result.Error!, 409)),
            ResultErrorType.Unauthorized => Unauthorized(ApiResponse<T>.Fail(result.Error!, 401)),
            ResultErrorType.Validation => BadRequest(ApiResponse<T>.Fail(result.Error!, 400)),
            _ => StatusCode(500, ApiResponse<T>.Fail(result.Error!, 500))
        };
    }
}

