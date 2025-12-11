import { readExampleInput } from "../../tools/read.js";
const exampleInput = readExampleInput("2025", "10");

/**
 * 
 * @param {string} input 
 * @returns {string | number}
 */
const solveMachine1 = (target, buttons) => {
    throw new Error("impossible");
};
export function part_a(input) {
    const list = input.split(/\r?\n/).map(line => line.split(" "));

    let solution = 0;
    for (let instruction of list) {
        let indicators = instruction.shift().slice(1, -1);
        let _joltages = instruction.pop().slice(1, -1).split(",").map(Number);
        let buttons = instruction.map(button => button.slice(1, -1).split(",").map(Number));

        const reachable = new Map();
        const initial = ".".repeat(indicators.length);
        reachable.set(initial, 0);
        const queue = [initial];
        for (const x of queue) {
            if (x === indicators) {
                solution += reachable.get(x);
            }
            for (const button of buttons) {
                let toggled = x.split("").map((ch, i) => button.includes(i) ? (ch === "." ? "#" : ".") : ch).join("");

                if (!reachable.has(toggled)) {
                    reachable.set(toggled, reachable.get(x) + 1);
                    queue.push(toggled);
                }
            }
        }
    }

    return solution;
}

/**
 * 
 * @param {string} input 
 * @returns {string | number}
 */
export function part_b(input) {
    const list = input.split(/\r?\n/).map(line => line.split(" "));

    let solution;

    for (let instruction of list) {
        let _indicators = instruction.shift().slice(1, -1);
        let joltages = instruction.pop().slice(1, -1).split(",").map(Number);
        let buttons = instruction.map(button => button.slice(1, -1).split(",").map(Number));

    }

    return solution;
}

part_a(exampleInput);
part_b(exampleInput);