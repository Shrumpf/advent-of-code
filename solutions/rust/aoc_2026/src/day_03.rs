use std::collections::HashSet;

use common::{Answer, Solution};

pub struct Day03;

impl Solution for Day03 {
    fn name(&self) -> &'static str {
        "Foggy Forest"
    }

    fn year(&self) -> &'static u16 {
        &2026
    }

    fn day(&self) -> &'static u32 {
        &3
    }

    fn part_a(&self, input: &str) -> Answer {
        let grid: Vec<Vec<char>> = input.lines().map(|line| line.chars().collect()).collect();

        let mut points: HashSet<(usize, usize)> = HashSet::new();
        let mut solution = 0;

        for y in 0..grid.len() {
            for x in 0..grid[y].len() {
                if grid[y][x] == '#' {
                    points.insert((y, x));
                }
            }
        }

        for &(py, px) in &points {
            for &(py2, px2) in &points {
                if py2 <= py || px2 <= px {
                    continue;
                }

                let distance_y = py2 - py;
                let distance_x = px2 - px;

                if distance_x != distance_y {
                    continue;
                }

                let b = &(py, px + distance_x);
                let c = &(py + distance_y, px);

                if points.contains(b) && points.contains(c) {
                    solution += 1;
                }
            }
        }

        solution.into()
    }

    fn part_b(&self, input: &str) -> Answer {
        let grid: Vec<Vec<char>> = input.lines().map(|line| line.chars().collect()).collect();

        let mut points: HashSet<(isize, isize)> = HashSet::new();
        let mut solution = 0;

        for y in 0..grid.len() {
            for x in 0..grid[y].len() {
                if grid[y][x] == '#' {
                    points.insert((y as isize, x as isize));
                }
            }
        }

        for &(py, px) in &points {
            for &(py2, px2) in &points {
                let distance_y = py2 - py;
                let distance_x = px2 - px;

                if distance_x <= 0 || distance_y < 0 {
                    continue;
                }

                let c = &(py2 + distance_x, px2 - distance_y);
                let d = &(py + distance_x, px - distance_y);

                if points.contains(d) && points.contains(c) {
                    solution += 1;
                }
            }
        }

        solution.into()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use common::load_example;
    use common::load_example_solution;

    #[test]
    fn part_a() {
        let year = *Day03.year();
        let day = *Day03.day();
        let part = common::Part::A;

        let input = load_example(year, day, part);
        let res = Day03.part_a(&input);
        let ans = load_example_solution(year, day, part);
        assert_eq!(res, ans);
    }

    #[test]
    fn part_b() {
        let year = *Day03.year();
        let day = *Day03.day();
        let part = common::Part::B;

        let input = load_example(year, day, part);
        let res = Day03.part_b(&input);
        let ans = load_example_solution(year, day, part);
        assert_eq!(res, ans);
    }
}
