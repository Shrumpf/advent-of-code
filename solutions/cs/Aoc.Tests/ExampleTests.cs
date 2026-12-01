using Aoc.Common;

namespace Aoc.Tests;

/// <summary>One example case: <c>Year</c>/<c>Day</c>/<c>Part</c>. ToString is the display name, e.g. <c>2026/01/a</c>.</summary>
public sealed record ExampleCase(int Year, int Day, string Part)
{
    public override string ToString() => Part == "-" ? "no matching C# solutions" : $"{Year}/{Input.Pad(Day)}/{Part}";
}

/// <summary>
/// Auto-discovers every C# solution and checks both parts against
/// <c>examples/YYYY/DD/DD{a|b}.solution.txt</c>. Unsolved parts (null) or missing/empty
/// example solutions are skipped, like the JS tests.
/// Narrow the run with the env vars <c>AOC_YEAR</c> and <c>AOC_DAY</c> (set by the justfile).
/// </summary>
public class ExampleTests
{
    private static int? EnvInt(string name) =>
        int.TryParse(Environment.GetEnvironmentVariable(name), out var v) ? v : null;

    public static IEnumerable<Func<ExampleCase>> Cases()
    {
        var year = EnvInt("AOC_YEAR");
        var day = EnvInt("AOC_DAY");
        var cases = Solutions.All
            .Where(s => (year is null || s.Year == year) && (day is null || s.Day == day))
            .SelectMany(s => new[] { "a", "b" }.Select(p => new ExampleCase(s.Year, s.Day, p)))
            .ToList();

        // TUnit fails on an empty data source; emit a placeholder that gets skipped instead.
        if (cases.Count == 0) cases.Add(new ExampleCase(year ?? 0, day ?? 0, "-"));

        return cases.Select(c => (Func<ExampleCase>)(() => c));
    }

    [Test]
    [MethodDataSource(nameof(Cases))]
    public async Task Example(ExampleCase c)
    {
        if (Solutions.Find(c.Year, c.Day) is null) Skip.Test($"No C# solution for {c.Year}/{Input.Pad(c.Day)}");

        var expected = Input.TryReadExampleSolution(c.Year, c.Day, c.Part);
        if (string.IsNullOrEmpty(expected)) Skip.Test($"No example solution for {c}");

        var input = Input.TryReadExampleInputFor(c.Year, c.Day, c.Part);
        if (input is null) Skip.Test($"No example input for {c}");

        var solution = Solutions.Find(c.Year, c.Day)!.Create();
        var actual = c.Part == "a" ? solution.PartA(input!) : solution.PartB(input!);
        if (actual is null) Skip.Test($"{c} is unsolved");

        await Assert.That(actual!.ToString()).IsEqualTo(expected);
    }
}
