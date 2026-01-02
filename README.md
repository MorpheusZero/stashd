# stashd

**stashd** is a simple CLI that can be used for archiving and creating backups of files in various formats. The easy to use CLI will make setting up CRON jobs for automated backups trivial. This tool has no external dependencies, is lightweight, and is free and open source software under the MIT license.

## Installation

To install stashd, clone the repository and build it:

```bash
git clone https://github.com/morpheuszero/stashd.git
cd stashd
go build -o stashd
```

Or install directly using Go:

```bash
go install github.com/morpheuszero/stashd@latest
```

## Usage

### Basic Command Structure

```bash
stashd [--verbose] [SOURCE_DIR] [OUTPUT_DIR]
```

### Examples

Archive a directory:

```bash
stashd /path/to/directory /output/path
```

### Setting up Automated Backups with CRON

Create a CRON job to run daily backups:

```bash
0 2 * * * /usr/local/bin/stashd /images /backups
```

This will run a backup every day at 2:00 AM, archiving `/images` to `/backups`.
