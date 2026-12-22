# Coin Dash: collect coins, dodge the red ones. Drawn in code.
# Arrow keys move, Space dashes.
extends Node2D

const SIZE = Vector2(640, 360)
var rng = RandomNumberGenerator.new()
var player = SIZE / 2
var facing = Vector2.RIGHT
var dash = 0.0
var trail = []
var coins = []
var foes = []
var score = 0
var flash = 0.0
var clock = 0.0

func _ready():
	# playtape passes the tape's seed here, so every take has the same luck.
	if OS.has_environment("PLAYTAPE_SEED"):
		rng.seed = int(OS.get_environment("PLAYTAPE_SEED"))
	else:
		rng.randomize()
	for _i in range(7):
		coins.append(spot())
	for _i in range(4):
		foes.append({"at": spot(), "v": Vector2(rng.randf_range(-90, 90), rng.randf_range(-90, 90))})

func spot():
	return Vector2(rng.randf_range(30, 610), rng.randf_range(50, 330))

func _physics_process(delta):
	clock += delta
	var want = Vector2(
		Input.get_action_strength("ui_right") - Input.get_action_strength("ui_left"),
		Input.get_action_strength("ui_down") - Input.get_action_strength("ui_up"))
	if want.length() > 0:
		facing = want.normalized()
	if Input.is_key_pressed(KEY_SPACE) and dash <= -0.3:
		dash = 0.18
	dash -= delta
	var speed = 620 if dash > 0 else 210
	player += (facing if dash > 0 else want.normalized()) * speed * delta
	player.x = clamp(player.x, 14, SIZE.x - 14)
	player.y = clamp(player.y, 14, SIZE.y - 14)
	trail.push_front(player)
	if trail.size() > 10:
		trail.pop_back()
	for i in range(coins.size()):
		if coins[i].distance_to(player) < 22:
			coins[i] = spot()
			score += 1
	for f in foes:
		f.at += f.v * delta
		if f.at.x < 12 or f.at.x > SIZE.x - 12:
			f.v.x *= -1
		if f.at.y < 12 or f.at.y > SIZE.y - 12:
			f.v.y *= -1
		if f.at.distance_to(player) < 22 and flash <= 0:
			score = max(0, score - 1)
			flash = 0.4
	flash -= delta
	update()

func _draw():
	for x in range(0, 640, 40):
		draw_line(Vector2(x, 0), Vector2(x, 360), Color(1, 1, 1, 0.04))
	for y in range(0, 360, 40):
		draw_line(Vector2(0, y), Vector2(640, y), Color(1, 1, 1, 0.04))
	for c in coins:
		var w = 4 + 7 * abs(sin(clock * 3 + c.x))
		draw_rect(Rect2(c - Vector2(w, 11), Vector2(w * 2, 22)), Color(1, 0.8, 0.3))
	for f in foes:
		draw_circle(f.at, 11, Color(0.95, 0.35, 0.35))
	for i in range(trail.size()):
		draw_circle(trail[i], 13 - i, Color(0.4, 0.85, 0.95, 0.25 - i * 0.02))
	draw_circle(player, 13, Color(1, 0.5, 0.5) if flash > 0 else Color(0.4, 0.85, 0.95))
	draw_circle(player + facing * 6, 4, Color(0.1, 0.15, 0.2))
	for i in range(score):
		draw_rect(Rect2(14 + i * 14, 12, 9, 14), Color(1, 0.8, 0.3))
