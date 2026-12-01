using System.Diagnostics;
using Aoc.Common;

// Runner: dotnet run --project Aoc -- <command> [day] [year] [part]
//   run [day] [year] [part]   run-year [year]   run-all
//   list [year]               list-all
//   bench [day] [year]        bench-year [year] bench-all
// Day and year default to today.

var today = DateTime.Now;
var command = args.ElementAtOrDefault(0) ?? "run";

int Arg(int index, int fallback) =>
    args.ElementAtOrDefault(index) is { Length: > 0 } s ? int.Parse(s) : fallback;

try
{
    return command switch
    {
        "run" => RunDay(Arg(2, today.Year), Arg(1, today.Day), args.ElementAtOrDefault(3)),
        "run-year" => RunYear(Arg(1, today.Year)),
        "run-all" => RunAll(),
        "list" => List(Arg(1, today.Year)),
        "list-all" => ListAll(),
        "bench" => Bench(Arg(2, today.Year), Arg(1, today.Day)),
        "bench-year" => BenchYear(Arg(1, today.Year)),
        "bench-all" => BenchAll(),
        _ => Usage(),
    };
}
catch (FormatException)
{
    return Usage();
}

static int RunDay(int year, int day, string? part = null, bool silent = false)
{
    var info = Solutions.Find(year, day);
    if (info is null)
    {
        if (!silent) Console.Error.WriteLine($"No C# solution for {year}/{Input.Pad(day)}.");
        return 1;
    }

    string input;
    try
    {
        input = Input.ReadInput(year, day);
    }
    catch (Exception ex) when (ex is FileNotFoundException or DirectoryNotFoundException)
    {
        Console.Error.WriteLine($"Input for {year}/{Input.Pad(day)} not found: {ex.Message}");
        return 1;
    }

    var solution = info.Create();
    var start = Stopwatch.GetTimestamp();
    Answer? a = null, b = null;
    if (part is null or "a") a = solution.PartA(input);
    if (part is null or "b") b = solution.PartB(input);
    var elapsed = Stopwatch.GetElapsedTime(start);

    Console.WriteLine($"Day {info.DayString}:");
    if (a is not null) Console.WriteLine($"  Part A: {a}");
    if (b is not null) Console.WriteLine($"  Part B: {b}");
    Console.WriteLine($"  Time: {elapsed.TotalMilliseconds:F2}ms");
    return 0;
}

static int RunYear(int year)
{
    var days = Solutions.ForYear(year).ToList();
    if (days.Count == 0)
    {
        Console.Error.WriteLine($"No solutions found for year {year}");
        return 1;
    }

    Console.WriteLine($"=== {year} ===");
    var start = Stopwatch.GetTimestamp();
    var failed = days.Count(d => RunDay(d.Year, d.Day) != 0);
    Console.WriteLine($"Total: {Stopwatch.GetElapsedTime(start).TotalMilliseconds:F2}ms ({days.Count - failed}/{days.Count} ok)");
    return failed == 0 ? 0 : 1;
}

static int RunAll()
{
    var result = 0;
    foreach (var year in Solutions.Years) result |= RunYear(year);
    return result;
}

static int List(int year)
{
    var days = Solutions.ForYear(year).ToList();
    if (days.Count == 0) Console.WriteLine($"No solutions for {year}");
    foreach (var d in days) Console.WriteLine(d.DayString);
    return 0;
}

static int ListAll()
{
    foreach (var group in Solutions.All.GroupBy(s => s.Year))
        Console.WriteLine($"{group.Key}: {group.Count()} days");
    return 0;
}

static int Bench(int year, int day)
{
    var info = Solutions.Find(year, day);
    if (info is null)
    {
        Console.Error.WriteLine($"No C# solution for {year}/{Input.Pad(day)}.");
        return 1;
    }
    Benchmark.Run(info);
    return 0;
}

static int BenchYear(int year)
{
    foreach (var d in Solutions.ForYear(year)) Benchmark.Run(d);
    return 0;
}

static int BenchAll()
{
    foreach (var d in Solutions.All) Benchmark.Run(d);
    return 0;
}

static int Usage()
{
    Console.Error.WriteLine("""
        Usage: Aoc <command> [args]
          run [day] [year] [a|b]   Run a day (defaults to today)
          run-year [year]          Run all days of a year
          run-all                  Run every solution
          list [year]              List solved days of a year
          list-all                 List solution counts per year
          bench [day] [year]       Benchmark a day -> benchmarks/YYYY/DD/cs.json
          bench-year [year]        Benchmark a year
          bench-all                Benchmark everything
        """);
    return 2;
}
