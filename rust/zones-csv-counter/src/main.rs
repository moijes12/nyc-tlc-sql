use clap::Parser;
use csv::ReaderBuilder;
use owo_colors::OwoColorize;
use std::{path::PathBuf, process};

// A simple Cli tool to count rows in the Zones CSV
#[derive(Parser)]
#[command(version, about)]
struct Cli {
    // Path to CSV
    file: PathBuf,
    // Include header in the row count
    #[arg(short, long)]
    include_header: bool,
}

fn main() {
    let args = Cli::parse();

    match count_lines(&args.file, args.include_header) {
        Ok(count) => {
            println!(
                "\n {} {}\n {} {}\n",
                "File:".dimmed(),
                args.file.display().bold(),
                "Rows:".dimmed(),
                count.bright_green().bold()
            );
        }
        Err(err) => {
            eprintln!("\n {} {}\n", "Error:".bright_red().bold(), err);
            process::exit(1);
        }
    }
}

fn count_lines(path: &PathBuf, include_header: bool) -> Result<usize, String> {
    let mut reader = ReaderBuilder::new()
        .has_headers(!include_header)
        .from_path(path)
        .map_err(|e| format!("Could not open '{}': {}", path.display(), e))?;

    Ok(reader.records().count())
}
