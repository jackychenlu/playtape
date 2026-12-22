# Record it:  playtape examples/godot3/demo.tape
# "godot3" is the Debian and Ubuntu package name; use your own command here.
Run "godot3 --path ."
Set Size 640x360
Set Seed 5
Set Timeout 60s

Output demo.gif
Output demo.mp4

# The engine's logo comes first. Wait off camera until the game's own
# background shows up in the top right corner.
Hide
WaitColor 630 8 #1f2b29 20s
Show

Wait 300ms
Hold Right 600ms
KeyDown Up
Wait 300ms
Press Space
Wait 200ms
KeyUp Up
Hold Left 900ms
KeyDown Down
KeyDown Left
Wait 500ms
Press Space
KeyUp Left
Wait 300ms
KeyUp Down
Hold Right 1200ms
Press Space
Wait 500ms
Screenshot shot.png
