function love.conf(t)
  t.window.title = "Brick Row"
  t.window.width, t.window.height = 640, 360
  t.window.vsync = 0 -- the hidden display has no refresh rate to wait for
  t.modules.audio, t.modules.sound, t.modules.joystick = false, false, false
end
