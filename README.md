# xentui
![screenshot](Screenshot_2026-12-26_12-24-58.png)<br>
TUI graphical display of system memory use and domain list for Linux-based Xen systems. Runs as a single, compiled binary. Requires 'xl' utility in the PATH. Written in Go. Uses bubbletea and lipgloss libraries. Vibe coded with Google Gemini. This is alpha-quality code, tested only on one PC. Even if you are very lazy, you should at least have an AI look at the code to see if there are security issues. You are running internet code on Dom0 for goodness sake! Since it was vibe coded, I am releasing this code into the public domain.

This is designed for QubesOS as a partial replacement for xentop. The advantage over xentop is that it displays a horizontal bar in the terminal, the length of which corresponds to the percentage of system memory used.

One way to run this on your system (assuming QubesOS on AMD64):

(Start a disposable qube)<br>
sudo apt install golang (or however you install the Go language on your distro)<br>
mkdir xentui && cd xentui<br>
go mod init xentui<br>
go get github.com/charmbracelet/bubbletea github.com/charmbracelet/lipgloss<br>
vim main.go<br>
(Paste in the contents of main.go, save, exit. Alternately, you could just use wget to copy the raw file from github)<br>
go run . --mock<br>
(You should see something that looks like the screenshot. Enter 'q' to exit)<br>
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o xentui .<br>
(Open a terminal in Dom0)<br>
qvm-run --pass-io disp8675 'cat ~/xentui/xentui' > ~/xentui<br>
chmod u+x xentui<br>
./xentui<br>
(Have fun!)<br>
