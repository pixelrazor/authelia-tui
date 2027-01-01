Output docs/assets/demo.gif

Set Shell "bash"
Set FontSize 14
Set Width 1200
Set Height 720
Set Padding 16
Set WindowBar Colorful
Set BorderRadius 12
Set Margin 18
Set MarginFill "#89b4fa"
Set Framerate 24
Set CursorBlink false
Set Theme "Catppuccin Mocha"
Set TypingSpeed 55ms

Hide
Type "./bin/authelia-tui --demo --theme catppuccin-mocha --no-mouse"
Enter
Sleep 1.2s
Show

# 1. Browse Users and switch across tabs
Sleep 1.0s
Down
Sleep 0.6s
Down
Sleep 0.6s
Type "2"
Sleep 0.9s
Type "3"
Sleep 1.0s
Type "4"
Sleep 0.9s
Type "5"
Sleep 0.9s
Type "6"
Sleep 1.0s

# 2. Live filtering on Users
Type "1"
Sleep 0.5s
Type "/"
Sleep 0.3s
Type "alice"
Sleep 0.8s
Escape
Sleep 0.4s
Escape
Sleep 0.5s

# 3. Create a new user modal + toast
Type "n"
Sleep 0.6s
Type "carol"
Tab
Type "Carol Danvers"
Tab
Type "carol@example.com"
Tab
Tab
Tab
Enter
Sleep 1.2s

# 4. Multi-select group membership checklist + cross-tab sync
Type "g"
Sleep 0.7s
Down
Sleep 0.3s
Space
Sleep 0.5s
Enter
Sleep 1.0s
Type "2"
Sleep 1.0s

# 5. Interactive access-control policy check on Rules tab
Type "3"
Sleep 0.6s
Type "c"
Sleep 0.7s
Enter
Sleep 1.2s

# 6. Command Palette
Ctrl+p
Sleep 0.7s
Type "validate"
Sleep 0.6s
Enter
Sleep 1.2s

# 7. Live-preview all 6 themes
Type "T"
Sleep 0.6s
Down
Sleep 0.6s
Down
Sleep 0.6s
Down
Sleep 0.6s
Down
Sleep 0.6s
Down
Sleep 0.6s
Escape
Sleep 0.8s

Hide
Type "q"
Sleep 0.2s
