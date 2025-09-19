# IP Counter

Usage

`go build -o ip-counter.exe`
`./ip-counter.exe -file <file> [-workers <number>]`

- -file - path to file with IP addresses
- -workers - number of workers (default: CPU count)

Example `./ip-counter.exe -file ips.txt -workers 4`

## File format

One IP per line:
192.168.1.1
10.0.0.1

