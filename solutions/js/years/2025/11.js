import { readExampleInput } from "../../tools/read.js";
const exampleInputA = readExampleInput("2025", "11", "a");
const exampleInputB = readExampleInput("2025", "11", "b");

/**
 * 
 * @param {string} input 
 * @returns {string | number}
 */
export function part_a(input) {
    const list = input.split(/\r?\n/).map(line => line.split(": ").map((outputs, idx) => idx === 0 ? outputs : outputs.split(" ")));
    let solution = 0;

    function findOutPaths(device) {
        const deviceOutputs = list.find(devices => devices[0] === device)[1];
        if (deviceOutputs.length > 1) {
            solution += deviceOutputs.length - (device == "you" ? 0 : 1);
        }

        for (const output of deviceOutputs) {
            if (output != "out") {
                findOutPaths(output);
            }
        }
    }

    findOutPaths("you");

    return solution;
}

/**
 * 
 * @param {string} input 
 * @returns {string | number}
 */
export function part_b(input) {
    const list = input.split(/\r?\n/).map(line => line.split(": ").map((outputs, idx) => idx === 0 ? outputs : outputs.split(" ")));
    let solution = 0;

    const cache = new Map();

    function findOutPaths(device, hasDac, hasFft) {
        const outputKey = `${device}-${hasDac}-${hasFft}`;
        if (cache.has(outputKey)) {
            return cache.get(outputKey);
        }

        let count = 0;
        const deviceOutputs = list.find(devices => devices[0] === device)[1];

        for (const output of deviceOutputs) {
            if (output != "out") {
                count += findOutPaths(output, hasDac || output == "dac", hasFft || output == "fft");
            } else if (hasDac && hasFft) {
                count++;
            }
        }

        cache.set(outputKey, count);

        return count;
    }


    solution = findOutPaths("svr", false, false);

    return solution;
}

part_a(exampleInputA);
part_b(exampleInputB);