use common::{Answer, Solution};
use itertools::Itertools;

pub struct Day01;

impl Solution for Day01 {
    fn name(&self) -> &'static str {
        "Dusty Shed"
    }

    fn year(&self) -> &'static u16 {
        &2026
    }

    fn day(&self) -> &'static u32 {
        &1
    }

    fn part_a(&self, input: &str) -> Answer {
        input
            .trim()
            .lines()
            .counts()
            .into_iter()
            .sorted_by(|(_, a), (_, b)| b.cmp(a))
            .take(3)
            .map(|(id, _)| id.parse::<u32>().unwrap())
            .product::<u32>()
            .into()
    }

    fn part_b(&self, input: &str) -> Answer {
        input
            .trim()
            .lines()
            .counts()
            .iter()
            .k_smallest_by(3, |(_, a), (_, b)| a.cmp(b))
            .map(|(id, _)| id.parse::<u32>().unwrap())
            .product::<u32>()
            .into()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use common::load_example;
    use common::load_example_solution;

    #[test]
    fn part_a() {
        let year = *Day01.year();
        let day = *Day01.day();
        let part = common::Part::A;

        let input = load_example(year, day, part);
        let res = Day01.part_a(&input);
        let ans = load_example_solution(year, day, part);
        assert_eq!(res, ans);
    }

    #[test]
    fn part_b() {
        let year = *Day01.year();
        let day = *Day01.day();
        let part = common::Part::B;

        let input = load_example(year, day, part);
        let res = Day01.part_b(&input);
        let ans = load_example_solution(year, day, part);
        assert_eq!(res, ans);
    }
}
