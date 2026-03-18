using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Mvc;
using UrlShortener.Common;
using UrlShortener.Controllers.Base;
using UrlShortener.Models.Requests;
using UrlShortener.Models.Response;
using UrlShortener.Services;

namespace UrlShortener.Controllers
{
    [ApiController]
    [Route("api/auth")]
    public class AuthController : BaseController
    {
        private readonly IAuthService _authService;

        public AuthController(IAuthService authService)
            => _authService = authService;

        [HttpPost("register")]
        public async Task<ActionResult<ApiResponse<AuthResponse>>> Register([FromBody] AuthRequest request)=> HandleResult(await _authService.RegisterAsync(request));

        [HttpPost("login")]
        public async Task<ActionResult<ApiResponse<AuthResponse>>> Login([FromBody] AuthRequest request)=> HandleResult(await _authService.LoginAsync(request));

        [HttpPost("refresh")]
        public async Task<ActionResult<ApiResponse<AuthResponse>>> Refresh([FromBody] RefreshTokenRequest request) => HandleResult(await _authService.RefreshAsync(request));

        [Authorize]
        [HttpPost("revoke")]
        public async Task<ActionResult<ApiResponse<bool>>> Revoke([FromBody] RefreshTokenRequest request) => HandleResult(await _authService.RevokeAsync(request));
    }
}
