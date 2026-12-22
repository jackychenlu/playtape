// Berry Hop: a tiny platformer, drawn in code. Arrows move, Space jumps.
const PLATFORMS = [[320, 348, 640], [150, 270, 130], [330, 210, 130], [510, 150, 130], [540, 285, 90]];
const BERRIES = [[110, 235], [150, 235], [190, 235], [300, 175], [360, 175], [480, 115], [540, 115], [540, 250]];

class Level extends Phaser.Scene {
  create() {
    const box = (key, w, h, color, r) => {
      const g = this.make.graphics({ add: false });
      g.fillStyle(color).fillRoundedRect(0, 0, w, h, r);
      g.generateTexture(key, w, h);
      g.destroy();
    };
    box('hero', 24, 28, 0xffd166, 7);
    box('berry', 14, 14, 0xef476f, 7);
    box('bit', 5, 5, 0xffffff, 1);

    for (let i = 0; i < 40; i++) {
      this.add.rectangle(Math.random() * 640, Math.random() * 300, 2, 2, 0x8fa3c8, Math.random());
    }
    const ground = this.physics.add.staticGroup();
    for (const [x, y, w] of PLATFORMS) {
      const floor = this.add.rectangle(x, y, w, y > 300 ? 24 : 14, 0x3f8f6b);
      ground.add(floor);
      // Jump up through platforms, land on top of them.
      Object.assign(floor.body.checkCollision, { down: false, left: false, right: false });
    }
    this.hero = this.physics.add.sprite(40, 300, 'hero').setCollideWorldBounds(true);
    this.physics.add.collider(this.hero, ground);

    this.score = 0;
    this.label = this.add.text(12, 10, 'Berries 0/8', { fontFamily: 'sans-serif', fontSize: '18px', color: '#eef2ff' });
    const berries = this.physics.add.group({ allowGravity: false });
    for (const [x, y] of BERRIES) {
      const b = berries.create(x, y, 'berry');
      this.tweens.add({ targets: b, y: y - 6, duration: 600, yoyo: true, repeat: -1, ease: 'Sine.inOut' });
    }
    this.physics.add.overlap(this.hero, berries, (_, b) => {
      this.add.particles(b.x, b.y, 'bit', { speed: { min: 40, max: 160 }, lifespan: 450, quantity: 12, tint: 0xef476f, stopAfter: 12 });
      b.destroy();
      this.label.setText(`Berries ${++this.score}/8`);
    });
    this.keys = this.input.keyboard.createCursorKeys();
  }

  update() {
    const dir = (this.keys.right.isDown ? 1 : 0) - (this.keys.left.isDown ? 1 : 0);
    this.hero.setVelocityX(dir * 190);
    if (this.keys.space.isDown && this.hero.body.blocked.down) {
      this.hero.setVelocityY(-430);
      this.tweens.add({ targets: this.hero, scaleX: 0.75, scaleY: 1.25, duration: 90, yoyo: true });
    }
  }
}

window.game = new Phaser.Game({
  type: Phaser.AUTO,
  width: 640,
  height: 360,
  backgroundColor: '#1b2333',
  banner: false,
  audio: { noAudio: true },
  physics: { default: 'arcade', arcade: { gravity: { y: 900 } } },
  scene: Level,
});
