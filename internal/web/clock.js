// playtape's clock. It runs before any of the page's own scripts and replaces
// everything a game reads time from, so the game only moves when playtape asks
// for the next frame. A slow machine then takes longer to record, but the
// recording itself stays smooth.
(() => {
  'use strict';
  const SEED = __SEED__;
  const EPOCH = Date.UTC(2025, 0, 1); // what Date says when the page opens

  const real = {
    raf: window.requestAnimationFrame.bind(window),
    setTimeout: window.setTimeout.bind(window),
    now: performance.now.bind(performance),
  };
  let now = 0; // milliseconds since the page opened, on the game's clock

  // --- random numbers: mulberry32, seeded from the tape
  let state = SEED >>> 0;
  Math.random = () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let t = state;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };

  // --- clocks
  performance.now = () => now;
  const RealDate = Date;
  const FakeDate = function (...args) {
    if (!new.target) return new RealDate(EPOCH + now).toString();
    return Reflect.construct(RealDate, args.length ? args : [EPOCH + now], new.target);
  };
  FakeDate.prototype = RealDate.prototype;
  FakeDate.prototype.constructor = FakeDate;
  FakeDate.now = () => Math.floor(EPOCH + now);
  FakeDate.parse = RealDate.parse;
  FakeDate.UTC = RealDate.UTC;
  window.Date = FakeDate;

  // --- timers
  let nextId = 1;
  const timers = new Map(); // id -> {at, every, fn, args}
  const addTimer = (fn, delay, args, repeat) => {
    const ms = Math.max(Number(delay) || 0, 0);
    const id = nextId++;
    timers.set(id, { at: now + ms, every: repeat ? Math.max(ms, 1) : 0, fn, args, id });
    return id;
  };
  window.setTimeout = (fn, delay, ...args) => addTimer(fn, delay, args, false);
  window.setInterval = (fn, delay, ...args) => addTimer(fn, delay, args, true);
  window.clearTimeout = window.clearInterval = (id) => { timers.delete(id); };

  // --- animation frames
  let frames = new Map();
  let playing = null; // the callbacks of the frame being drawn right now
  window.requestAnimationFrame = (fn) => {
    const id = nextId++;
    frames.set(id, fn);
    return id;
  };
  window.cancelAnimationFrame = (id) => {
    frames.delete(id);
    if (playing) playing.delete(id);
  };
  if (window.requestIdleCallback) {
    window.requestIdleCallback = (fn) =>
      addTimer(() => fn({ didTimeout: false, timeRemaining: () => 10 }), 1, [], false);
    window.cancelIdleCallback = (id) => { timers.delete(id); };
  }

  // --- loading: files still arrive in real time, so the game's clock stops
  // until they are in. Otherwise a slow disk would change what gets recorded.
  let loading = 0;
  let loadedAt = 0; // real time of the last change
  const track = (promise) => {
    loading++;
    let open = true;
    const done = () => {
      if (!open) return;
      open = false;
      loading--;
      loadedAt = real.now();
    };
    // Some requests never end (streams, long polls). Stop waiting for those.
    real.setTimeout(done, 10000);
    Promise.resolve(promise).then(done, done);
    return promise;
  };
  const wrap = (owner, name) => {
    const original = owner && owner[name];
    if (typeof original !== 'function') return;
    owner[name] = function (...args) { return track(original.apply(this, args)); };
  };
  wrap(window, 'fetch');
  wrap(window, 'createImageBitmap');
  if (window.Response) {
    for (const m of ['arrayBuffer', 'blob', 'json', 'text']) wrap(Response.prototype, m);
  }
  if (window.WebAssembly) {
    for (const m of ['compile', 'compileStreaming', 'instantiate', 'instantiateStreaming']) wrap(WebAssembly, m);
  }
  if (window.BaseAudioContext) wrap(BaseAudioContext.prototype, 'decodeAudioData');
  if (window.FontFace) wrap(FontFace.prototype, 'load');
  const untilEvent = (target, names) =>
    new Promise((ok) => names.forEach((n) => target.addEventListener(n, ok, { once: true })));
  if (window.XMLHttpRequest) {
    const send = XMLHttpRequest.prototype.send;
    XMLHttpRequest.prototype.send = function (...args) {
      track(untilEvent(this, ['loadend']));
      return send.apply(this, args);
    };
  }
  if (window.HTMLImageElement) {
    const src = Object.getOwnPropertyDescriptor(HTMLImageElement.prototype, 'src');
    if (src && src.set) {
      Object.defineProperty(HTMLImageElement.prototype, 'src', {
        ...src,
        set(v) {
          if (v) track(untilEvent(this, ['load', 'error']));
          src.set.call(this, v);
        },
      });
    }
  }

  // --- stepping
  const call = (fn, args) => {
    try {
      if (typeof fn === 'function') fn.apply(window, args);
      else (0, eval)(String(fn));
    } catch (e) {
      // Report it like any uncaught error, and keep the other callbacks going.
      if (window.reportError) window.reportError(e); else console.error(e);
    }
  };
  // One real task, so promises and messages posted by the game get delivered.
  const breathe = () => new Promise((ok) => real.setTimeout(ok, 0));
  const settle = async () => {
    await breathe();
    while (loading > 0) await new Promise((ok) => real.setTimeout(ok, 2));
    await breathe();
  };

  const runTimers = async (until) => {
    // The cap stops a game that keeps adding zero-delay timers.
    for (let i = 0; i < 10000; i++) {
      let next = null;
      for (const t of timers.values()) {
        if (t.at <= until && (!next || t.at < next.at || (t.at === next.at && t.id < next.id))) next = t;
      }
      if (!next) return;
      now = Math.max(now, next.at);
      if (next.every) next.at = now + next.every; else timers.delete(next.id);
      call(next.fn, next.args);
      await null; // let promise callbacks run between timers, as a browser does
    }
  };

  const moveAnimations = () => {
    if (!document.getAnimations) return;
    for (const a of document.getAnimations()) {
      // First sight of a CSS animation or transition: take it over from here.
      if (a.__playtapeAt === undefined) {
        a.__playtapeAt = now - (Number(a.currentTime) || 0);
        a.pause();
      }
      try {
        const t = now - a.__playtapeAt;
        const end = a.effect ? a.effect.getComputedTiming().endTime : Infinity;
        if (t >= end) a.finish(); else a.currentTime = t;
      } catch (e) { /* an endless animation cannot finish; leave it */ }
    }
  };

  const step = async (ms) => {
    await settle();
    const target = now + ms;
    await runTimers(target);
    now = target;
    await new Promise((ok) => real.raf(ok)); // draw inside a real frame, so WebGL is shown
    playing = frames;
    frames = new Map();
    for (const [id, fn] of playing) {
      playing.delete(id);
      call(fn, [now]);
    }
    playing = null;
    moveAnimations();
    await settle();
    await new Promise((ok) => real.raf(ok)); // and wait for the browser to show it
    return now;
  };
  Object.defineProperty(window, '__playtape', { value: { step, settle }, enumerable: false });
})();
