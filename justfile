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

# run part 1 of a day (defaults to today), e.g. `just part1 2026 1`
part1 year=datetime("%Y") day=datetime("%-d"): (_run "1" year day)

# run part 2 of a day (defaults to today), e.g. `just part2 2026 1`
part2 year=datetime("%Y") day=datetime("%-d"): (_run "2" year day)

# run both parts of a day (defaults to today)
solve year=datetime("%Y") day=datetime("%-d"): (_run "1" year day) (_run "2" year day)

[private]
_run part year day:
    @$d = Get-ChildItem -Directory '{{year}}' -Filter '{{day}}-*' -ErrorAction SilentlyContinue | Select-Object -First 1; if (-not $d) { Write-Host 'no folder for {{year}} day {{day}}, run: just fetch {{year}} {{day}}'; exit 1 }; Write-Host '--- {{year}} day {{day}} part {{part}}'; $exe = Join-Path $env:TEMP 'aoc-{{year}}-{{day}}-part{{part}}.exe'; go -C $d.FullName build -o $exe ./part{{part}}; if ($LASTEXITCODE) { exit $LASTEXITCODE }; Push-Location $d.FullName; $sw = [Diagnostics.Stopwatch]::StartNew(); & $exe; $code = $LASTEXITCODE; $sw.Stop(); Pop-Location; Write-Host ('--- took {0:N2} ms' -f $sw.Elapsed.TotalMilliseconds); exit $code
