using System.Reflection;

namespace Aoc.Common;

public static class Input
{
    public static string RepoRoot { get; } =
        typeof(Input).Assembly
            .GetCustomAttributes<AssemblyMetadataAttribute>()
            .Single(a => a.Key == "RepoRoot").Value!;

    private static string InputsDir => Path.Combine(RepoRoot, "inputs");
    private static string ExamplesDir => Path.Combine(RepoRoot, "examples");

    public static string ReadInput(int year, int day)
    {
        var d = Pad(day);
        return Read(Path.Combine(InputsDir, year.ToString(), d, $"{d}.input.txt"));
    }

    public static string ReadExampleInput(int year, int day, string? part = null)
    {
        var d = Pad(day);
        return Read(Path.Combine(ExamplesDir, year.ToString(), d, $"{d}{part}.input.txt"));
    }

    public static string ReadExampleSolution(int year, int day, string part = "a")
    {
        var d = Pad(day);
        return Read(Path.Combine(ExamplesDir, year.ToString(), d, $"{d}{part}.solution.txt"));
    }

    public static string? TryReadExampleInputFor(int year, int day, string part)
    {
        var d = Pad(day);
        var dir = Path.Combine(ExamplesDir, year.ToString(), d);
        var specific = Path.Combine(dir, $"{d}{part}.input.txt");

        if (File.Exists(specific))
        {
            return Read(specific);
        }

        var shared = Path.Combine(dir, $"{d}.input.txt");

        if (File.Exists(shared))
        {
            return Read(shared);
        }

        return null;
    }

    public static string? TryReadExampleSolution(int year, int day, string part)
    {
        var d = Pad(day);
        var path = Path.Combine(ExamplesDir, year.ToString(), d, $"{d}{part}.solution.txt");
        return File.Exists(path) ? Read(path) : null;
    }

    public static string Pad(int day) => day.ToString("00");

    private static string Read(string path) => File.ReadAllText(path).Trim();
}
