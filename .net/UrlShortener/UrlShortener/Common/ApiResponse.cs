namespace UrlShortener.Common
{
    public class ApiResponse<T>
    {
        public bool Success { get; private set; }
        public T? Data { get; private set; }
        public string? Error { get; private set; }
        public int StatusCode { get; private set; }

        private ApiResponse(bool success, T? data, string? error, int statusCode)
        {
            Success = success;
            Data = data;
            Error = error;
            StatusCode = statusCode;
        }

        public static ApiResponse<T> Ok(T data) =>
            new(true, data, null, 200);

        public static ApiResponse<T> Created(T data) =>
            new(true, data, null, 201);

        public static ApiResponse<T> Fail(string error, int statusCode) =>
            new(false, default, error, statusCode);
    }
}
