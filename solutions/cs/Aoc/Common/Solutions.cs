using System.Text.RegularExpressions;

namespace Aoc.Common;

public sealed record SolutionInfo(int Year, int Day, Type Type)
{
    public string DayString => Day.ToString("00");
    public ISolution Create() => (ISolution)Activator.CreateInstance(Type)!;
    public override string ToString() => $"{Year}/{DayString}";
}

/// <summary>Discovers solutions via reflection: <c>Aoc.Y{year}.Day{DD}</c> implementing <see cref="ISolution"/>.</summary>
public static partial class Solutions
{
    [GeneratedRegex(@"^Aoc\.Y(?<year>\d{4})\.Day(?<day>\d{2})$")]
    private static partial Regex NamePattern();

    public static IReadOnlyList<SolutionInfo> All { get; } = Discover();

    private static List<SolutionInfo> Discover() =>
        [.. typeof(ISolution).Assembly.GetTypes()
            .Where(t => t is { IsClass: true, IsAbstract: false } && typeof(ISolution).IsAssignableFrom(t))
            .Select(t => (Type: t, Match: NamePattern().Match(t.FullName ?? "")))
            .Where(x => x.Match.Success)
            .Select(x => new SolutionInfo(
                int.Parse(x.Match.Groups["year"].Value),
                int.Parse(x.Match.Groups["day"].Value),
                x.Type))
            .OrderBy(s => s.Year).ThenBy(s => s.Day)];

    public static SolutionInfo? Find(int year, int day) =>
        All.FirstOrDefault(s => s.Year == year && s.Day == day);

    public static IEnumerable<SolutionInfo> ForYear(int year) => All.Where(s => s.Year == year);

    public static IEnumerable<int> Years => All.Select(s => s.Year).Distinct();
}
