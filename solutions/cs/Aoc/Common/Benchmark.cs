using System.Diagnostics;
using System.Text.Json;
using System.Text.Json.Serialization;

namespace Aoc.Common;

public static class Benchmark
{
    public const int Warmup = 10;
    public const int Iterations = 100;

    public sealed record PartResult(
        [property: JsonPropertyName("time")] double Time,
        [property: JsonPropertyName("iterations")] int Iterations,
        [property: JsonPropertyName("memory")] long Memory);

    public sealed record DayResult(
        [property: JsonPropertyName("part_a")] PartResult PartA,
        [property: JsonPropertyName("part_b")] PartResult PartB);

    private static readonly JsonSerializerOptions JsonOptions = new() { WriteIndented = true };

    public static PartResult Measure(Func<Answer?> fn)
    {
        for (var i = 0; i < Warmup; i++) fn();

        var best = long.MaxValue;
        for (var i = 0; i < Iterations; i++)
        {
            var start = Stopwatch.GetTimestamp();
            fn();
            best = Math.Min(best, Stopwatch.GetTimestamp() - start);
        }

        var ns = best * (1_000_000_000.0 / Stopwatch.Frequency);
        return new PartResult(ns, Iterations, GC.GetTotalMemory(false));
    }

    public static void Run(SolutionInfo info)
    {
        Console.WriteLine($"Benchmarking {info.Year} day {info.Day}");
        var input = Input.ReadInput(info.Year, info.Day);
        var solution = info.Create();

        var result = new DayResult(
            Measure(() => solution.PartA(input)),
            Measure(() => solution.PartB(input)));

        var dir = Path.Combine(Input.RepoRoot, "benchmarks", info.Year.ToString(), info.DayString);
        Directory.CreateDirectory(dir);
        var path = Path.Combine(dir, "cs.json");
        File.WriteAllText(path, JsonSerializer.Serialize(result, JsonOptions));
        Console.WriteLine($"  Part A: {Format(result.PartA.Time)}");
        Console.WriteLine($"  Part B: {Format(result.PartB.Time)}");
        Console.WriteLine($"  -> {Path.GetRelativePath(Input.RepoRoot, path)}");
    }

    private static string Format(double ns) => ns switch
    {
        < 1_000 => $"{ns:F0}ns",
        < 1_000_000 => $"{ns / 1_000:F2}µs",
        _ => $"{ns / 1_000_000:F2}ms",
    };
}
