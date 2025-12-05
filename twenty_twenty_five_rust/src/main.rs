use std::num::ParseIntError;

pub mod input;

fn main() {
    println!("starting");

    let mut position = 50;
    let mut zero_count = 0;

    // println!("Input {}", input::INPUT)

    for line in input::INPUT_ONE.trim().lines() {
        let num = get_number_from_command(line).expect(&format!("failed to parse line {}", line));
        if line.starts_with('L') {
            position -= num;
        } else {
            position += num;
        }

        position = position % 100;

        if position == 0 {
            zero_count += 1;
        }
    }

    println!("Final zero: {}", zero_count);
}

// get 2 from L2 or 25 from R25
fn get_number_from_command(command: &str) -> Result<i32, ParseIntError> {
    let num_as_string: String = command.chars().skip(1).collect();

    let parsed = num_as_string.parse::<i32>()?;

    Ok(parsed)
}
