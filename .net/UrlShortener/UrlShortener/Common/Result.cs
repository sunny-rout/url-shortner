namespace UrlShortener.Common
{
    public class Result<T>
    {
        public bool IsSuccess { get; private set; }
        public T? Value { get; private set; }
        public string? Error { get; private set; }
        public ResultErrorType ErrorType { get; private set; }

        private Result(bool isSuccess, T? value, string? error, ResultErrorType errorType)
        {
            IsSuccess = isSuccess;
            Value = value;
            Error = error;
            ErrorType = errorType;
        }

        public static Result<T> Success(T value) =>
            new(true, value, null, ResultErrorType.None);

        public static Result<T> Failure(string error, ResultErrorType errorType) =>
            new(false, default, error, errorType);
    }

    public enum ResultErrorType
    {
        None,
        NotFound,
        Conflict,
        Unauthorized,
        Validation,
        Internal
    }
}
