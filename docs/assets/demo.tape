# Roteiro VHS para gerar docs/assets/demo.gif
# Uso: vhs docs/assets/demo.tape

Output docs/assets/demo.gif

Set Shell "bash"
Set FontSize 15
Set Width 1100
Set Height 620
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 45ms

Type "matiz solar --status"
Enter
Sleep 2s

Type "matiz audit | tail -n 12"
Enter
Sleep 2.5s

Type "matiz solar --dry-run --log-level debug"
Enter
Sleep 2.5s

Type "matiz doctor"
Enter
Sleep 3s
