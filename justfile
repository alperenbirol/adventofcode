set windows-shell := ["powershell.exe", "-NoLogo", "-NoProfile", "-Command"]

# list available commands
default:
    @just --list

# fetch a puzzle (and input.txt if .aoc-session exists), e.g. `just fetch 2026 1`
fetch year day:
    go -C tools/fetch run . -year {{year}} -day {{day}} -out ../..

# fetch today's puzzle
today:
    go -C tools/fetch run . -out ../..

# run a day's solution (defaults to today), e.g. `just solve 2026 1`
solve year=datetime("%Y") day=datetime("%-d"):
    @$d = Get-ChildItem -Directory '{{year}}' -Filter '{{day}}-*' -ErrorAction SilentlyContinue | Select-Object -First 1; if (-not $d) { Write-Host 'no folder for {{year}} day {{day}}, run: just fetch {{year}} {{day}}'; exit 1 }; go -C $d.FullName run .
