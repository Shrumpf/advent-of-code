use common::{Answer, Solution};

pub struct Day02;

impl Solution for Day02 {
    fn name(&self) -> &'static str {
        "Fulimnating Farmland"
    }

    fn year(&self) -> &'static u16 {
        &2026
    }

    fn day(&self) -> &'static u32 {
        &2
    }

    fn part_a(&self, input: &str) -> Answer {
        const WAY: [char; 6] = ['r', 'o', 'y', 'g', 'b', 'v'];

        input
            .trim()
            .chars()
            .fold(0, |acc, char| {
                let mut position = acc + 1;

                while WAY[position % WAY.len()] != char {
                    position += 1;
                }

                position
            })
            .into()
    }

    fn part_b(&self, input: &str) -> Answer {
        (input.trim().len() * 6 - 5).into()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use common::load_example;
    use common::load_example_solution;

    #[test]
    fn part_a() {
        let year = *Day02.year();
        let day = *Day02.day();
        let part = common::Part::A;

        let input = load_example(year, day, part);
        let res = Day02.part_a(&input);
        let ans = load_example_solution(year, day, part);
        assert_eq!(res, ans);
    }

    #[test]
    fn part_b() {
        let year = *Day02.year();
        let day = *Day02.day();
        let part = common::Part::B;

        let input = load_example(year, day, part);
        let res = Day02.part_b(&input);
        let ans = load_example_solution(year, day, part);
        assert_eq!(res, ans);
    }
}
