-- Brick Row: a tiny brick breaker, drawn in code. Left/Right moves, Space serves.
local W, H = 640, 360
local paddle, ball, bricks, bits, score, shake
local colors = { { .96, .45, .40 }, { .98, .75, .35 }, { .45, .82, .60 }, { .42, .68, .96 } }

function love.load()
  -- playtape passes the tape's seed here, so every take has the same luck.
  love.math.setRandomSeed(tonumber(os.getenv("PLAYTAPE_SEED")) or os.time())
  love.graphics.setNewFont(18)
  paddle = { x = W / 2 - 45, w = 90 }
  ball = { x = W / 2, y = 318, vx = 0, vy = 0, stuck = true }
  bricks, bits, score, shake = {}, {}, 0, 0
  for row = 1, 4 do
    for col = 0, 9 do
      bricks[#bricks + 1] = { x = 22 + col * 60, y = 30 + row * 22, w = 54, h = 16, c = colors[row] }
    end
  end
end

function love.keypressed(key)
  if key == "space" and ball.stuck then
    ball.stuck, ball.vx, ball.vy = false, love.math.random(90, 150), -380
  elseif key == "escape" then
    love.event.quit()
  end
end

local function burst(b)
  for _ = 1, 10 do
    bits[#bits + 1] = { x = b.x + b.w / 2, y = b.y + b.h / 2, c = b.c, t = .6,
      vx = love.math.random(-140, 140), vy = love.math.random(-160, 40) }
  end
end

function love.update(dt)
  dt = math.min(dt, 1 / 30)
  local dir = (love.keyboard.isDown("right") and 1 or 0) - (love.keyboard.isDown("left") and 1 or 0)
  paddle.x = math.max(0, math.min(W - paddle.w, paddle.x + dir * 380 * dt))
  if ball.stuck then ball.x = paddle.x + paddle.w / 2 end
  ball.x, ball.y = ball.x + ball.vx * dt, ball.y + ball.vy * dt
  if ball.x < 7 then ball.x, ball.vx = 7, math.abs(ball.vx) end
  if ball.x > W - 7 then ball.x, ball.vx = W - 7, -math.abs(ball.vx) end
  if ball.y < 7 then ball.y, ball.vy = 7, math.abs(ball.vy) end
  if ball.vy > 0 and ball.y > 323 and ball.y < 340 and ball.x > paddle.x - 6 and ball.x < paddle.x + paddle.w + 6 then
    ball.vy, ball.vx = -math.abs(ball.vy) - 6, (ball.x - paddle.x - paddle.w / 2) * 3
  end
  if ball.y > H + 20 then ball.stuck, ball.vx, ball.vy, ball.y = true, 0, 0, 318 end
  for i = #bricks, 1, -1 do
    local b = bricks[i]
    if ball.x > b.x - 6 and ball.x < b.x + b.w + 6 and ball.y > b.y - 6 and ball.y < b.y + b.h + 6 then
      table.remove(bricks, i)
      burst(b)
      ball.vy, score, shake = -ball.vy, score + 10, .15
      break
    end
  end
  for i = #bits, 1, -1 do
    local p = bits[i]
    p.t, p.vy, p.x, p.y = p.t - dt, p.vy + 500 * dt, p.x + p.vx * dt, p.y + p.vy * dt
    if p.t <= 0 then table.remove(bits, i) end
  end
  shake = math.max(0, shake - dt)
end

function love.draw()
  love.graphics.clear(.09, .10, .16)
  if shake > 0 then love.graphics.translate(love.math.random(-2, 2), love.math.random(-2, 2)) end
  for _, b in ipairs(bricks) do
    love.graphics.setColor(b.c)
    love.graphics.rectangle("fill", b.x, b.y, b.w, b.h, 3)
  end
  for _, p in ipairs(bits) do
    love.graphics.setColor(p.c[1], p.c[2], p.c[3], p.t / .6)
    love.graphics.rectangle("fill", p.x, p.y, 5, 5)
  end
  love.graphics.setColor(.93, .94, .98)
  love.graphics.rectangle("fill", paddle.x, 330, paddle.w, 10, 5)
  love.graphics.circle("fill", ball.x, ball.y, 7)
  love.graphics.print("Score " .. score, 12, 8)
end
