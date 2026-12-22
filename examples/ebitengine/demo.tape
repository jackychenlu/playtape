# Record it:  playtape examples/ebitengine/demo.tape
# The first run compiles the game, which can take a few minutes.
Run "go run ."
Set Size 640x360
Set Seed 3
Set Cursor on
Set Timeout 5m

Output demo.gif
Output demo.mp4

Wait 800ms
Move 190 302 400ms
Click
Move 521 110 500ms
Click
Wait 200ms
Move 394 98 400ms
Click
Move 312 124 400ms
Click
Wait 100ms
Move 172 222 400ms
Click
Wait 700ms
Screenshot shot.png
