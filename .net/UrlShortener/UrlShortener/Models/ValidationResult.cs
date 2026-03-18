namespace UrlShortener.Models
{
    public class ValidationResult
    {
        public bool IsValid { get; private set; }
        public string? ErrorMessage { get; private set; }

        private ValidationResult(bool isValid, string? errorMessage = null)
        {
            IsValid = isValid;
            ErrorMessage = errorMessage;
        }

        public static ValidationResult Ok() => new(true);
        public static ValidationResult Fail(string message) => new(false, message);
    }
}
