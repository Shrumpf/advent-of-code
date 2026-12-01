import { readExampleInput } from "../../tools/read.js";
const exampleInput = readExampleInput("2026", "01");

/**
 *
 * @param {string} input
 * @returns {string | number}
 */
export function part_a(input) {
    const list = input.split(/\r?\n/);
    let solution;

    var count = list.reduce((acc, curr) => {
      acc[curr] = (acc[curr] || 0) + 1;
      return acc;
    }, {});

    var res = Object.entries(count).sort(([,a],[,b]) => b-a);

    solution = (parseInt(res[0]) * parseInt(res[1]) * parseInt(res[2]))

    return solution;
}

/**
 *
 * @param {string} input
 * @returns {string | number}
 */
export function part_b(input) {
    const list = input.split(/\r?\n/);
    let solution;

    var count = list.reduce((acc, curr) => {
      acc[curr] = (acc[curr] || 0) + 1;
      return acc;
    }, {});

    var res = Object.entries(count).sort(([,a],[,b]) => a-b);

    solution = (parseInt(res[0]) * parseInt(res[1]) * parseInt(res[2]))

    return solution;
}

part_a(exampleInput);
part_b(exampleInput);
