use anyhow::{Context, Result};
use common::{load, Solution};
use serde::Serialize;
use std::fs;
use std::hint::black_box;
use std::path::PathBuf;
use std::time::Instant;

use crate::args::BenchmarkArgs;
use crate::{get_year, get_years};

#[derive(Serialize)]
struct Benchmark {
    part_a: Measurement,
    part_b: Measurement,
}

#[derive(Serialize)]
struct Measurement {
    time: u128,
    iterations: u32,
}

fn benchmark_solution(solution: &dyn Solution) -> Result<Benchmark> {
    println!(
        "Benchmarking {} day {:02}: {}",
        solution.year(),
        solution.day(),
        solution.name()
    );

    let input = load(*solution.year(), *solution.day()).with_context(|| {
        format!(
            "Failed to load input for {} day {:02}",
            solution.year(),
            solution.day()
        )
    })?;

    let results = Benchmark {
        part_a: measure_performance(|| solution.part_a(black_box(&input))),
        part_b: measure_performance(|| solution.part_b(black_box(&input))),
    };

    let benchmark_dir = PathBuf::from("../../benchmarks")
        .join(solution.year().to_string())
        .join(format!("{:02}", solution.day()));

    fs::create_dir_all(&benchmark_dir)?;

    let json = serde_json::to_string_pretty(&results)?;
    fs::write(benchmark_dir.join("rust.json"), json)?;

    println!("  Part A: {}ns", results.part_a.time);
    println!("  Part B: {}ns", results.part_b.time);

    Ok(results)
}

pub fn benchmark(cmd: &BenchmarkArgs) -> Result<()> {
    let solutions = get_year(cmd.year);
    let solution = solutions
        .iter()
        .find(|s| s.day() == &cmd.day)
        .with_context(|| format!("No solution for day {} in year {}", cmd.day, cmd.year))?;

    benchmark_solution(*solution)?;

    Ok(())
}

pub fn benchmark_all() -> Result<()> {
    let years = get_years();

    for year in years {
        for solution in year {
            benchmark_solution(*solution)?;
        }
    }

    Ok(())
}

fn measure_performance<F, T>(mut f: F) -> Measurement
where
    F: FnMut() -> T,
{
    // Warmup
    for _ in 0..10 {
        black_box(f());
    }

    let iterations = 100;
    let mut times = Vec::with_capacity(iterations as usize);

    // Measure
    for _ in 0..iterations {
        let start = Instant::now();
        black_box(f());
        times.push(start.elapsed().as_nanos());
    }

    Measurement {
        time: *times.iter().min().unwrap(),
        iterations,
    }
}
