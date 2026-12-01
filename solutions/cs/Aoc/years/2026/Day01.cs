using Aoc.Common;

namespace Aoc.Y2026;

public sealed class Day01 : ISolution
{
    public Answer? PartA(string input)
    {
        return input
            .Split('\n', StringSplitOptions.TrimEntries | StringSplitOptions.RemoveEmptyEntries)
            .Select(int.Parse)
            .CountBy(l => l)
            .OrderByDescending(g => g.Value)
            .Select(g => g.Key)
            .Take(3)
            .Aggregate(1, (acc, n) => acc * n);
    }

    public Answer? PartB(string input)
    {
        return input
            .Split('\n', StringSplitOptions.TrimEntries | StringSplitOptions.RemoveEmptyEntries)
            .Select(int.Parse)
            .CountBy(l => l)
            .OrderBy(g => g.Value)
            .Select(g => g.Key)
            .Take(3)
            .Aggregate(1, (acc, n) => acc * n);
    }
}
