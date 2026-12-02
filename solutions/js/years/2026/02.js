import { readExampleInput } from "../../tools/read.js";
const exampleInputA = readExampleInput("2026", "02", "a");
const exampleInputB = readExampleInput("2026", "02", "b")

/**
 *
 * @param {string} input
 * @returns {string | number}
 */
export function part_a(input) {
  const list = input.split("");
  let way = "roygbv".repeat(1000);
  let currentIndex = 0;
  let solution = 0;

  for (let instruction of list) {
    var steps = way.indexOf(instruction, currentIndex + 1);
    solution += steps - currentIndex;
    currentIndex = steps;
  }

  return solution;
}

/**
 *
 * @param {string} input
 * @returns {string | number}
 */
export function part_b(input) {
  return 6 * input.length - 5;
}

part_a(exampleInputA);
part_b(exampleInputB);
