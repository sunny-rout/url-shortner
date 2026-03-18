namespace UrlShortener.Services
{
    public class ShortCodeGenerator : IShortCodeGenerator
    {
        private const string Chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789";
        private readonly Random _rng = new();

        public string Generate(int length) =>
            new string(Enumerable.Range(0, length)
                .Select(_ => Chars[_rng.Next(Chars.Length)])
                .ToArray());
    }
}
