#!/usr/bin/env node
// A stand-in for Chrome that speaks just enough of the DevTools protocol to
// run playtape's web tests where no browser is installed. Pages run in jsdom
// and 2D canvases are drawn by @napi-rs/canvas. It has no layout, no CSS and no
// WebGL, so a pass here does NOT prove that a game records well in Chrome.
import { createCanvas } from '@napi-rs/canvas';
import { JSDOM, VirtualConsole } from 'jsdom';
import { WebSocketServer } from 'ws';

const server = new WebSocketServer({ host: '127.0.0.1', port: 0 });
server.on('listening', () => {
  process.stderr.write(`\nDevTools listening on ws://127.0.0.1:${server.address().port}/devtools/browser/fake\n`);
});
process.on('uncaughtException', (e) => process.stderr.write(`fakechrome: ${e.stack}\n`));

server.on('connection', (ws) => {
  let dom = null;
  let size = { width: 800, height: 600 };
  const scripts = [];
  const send = (msg) => ws.send(JSON.stringify(msg));
  const event = (method, params = {}) => send({ sessionId: 'page', method, params });

  const methods = {
    'Target.createTarget': () => ({ targetId: 'target' }),
    'Target.attachToTarget': () => ({ sessionId: 'page' }),
    'Page.enable': () => ({}),
    'Runtime.enable': () => ({}),
    'Emulation.setFocusEmulationEnabled': () => ({}),
    'Emulation.setDeviceMetricsOverride': (p) => { size = p; return {}; },
    'Page.addScriptToEvaluateOnNewDocument': (p) => { scripts.push(p.source); return { identifier: '1' }; },
    'Browser.close': () => { setTimeout(() => process.exit(0), 20); return {}; },

    'Page.navigate': async ({ url }) => {
      const console = new VirtualConsole();
      console.on('jsdomError', (e) => event('Runtime.exceptionThrown', {
        exceptionDetails: { text: 'Uncaught', exception: { description: String(e.cause?.stack ?? e.detail?.stack ?? e.message) } },
      }));
      dom = await JSDOM.fromURL(url, {
        runScripts: 'dangerously', resources: 'usable', pretendToBeVisual: true, virtualConsole: console,
        beforeParse(window) {
          window.innerWidth = size.width;
          window.innerHeight = size.height;
          window.focus = () => {};
          window.CanvasRenderingContext2D ??= class CanvasRenderingContext2D {}; // engines check that it exists
          for (const s of scripts) window.eval(s);
        },
      });
      const loaded = () => event('Page.loadEventFired');
      if (dom.window.document.readyState === 'complete') setTimeout(loaded, 0);
      else dom.window.addEventListener('load', () => setTimeout(loaded, 0));
      return { frameId: 'frame' };
    },

    'Runtime.evaluate': async ({ expression, awaitPromise }) => {
      try {
        const v = dom.window.eval(expression);
        const value = awaitPromise ? await v : v;
        return { result: { type: typeof value, value } };
      } catch (e) {
        return { result: {}, exceptionDetails: { text: String(e) } };
      }
    },

    'Input.dispatchKeyEvent': (p) => {
      const { document, KeyboardEvent } = dom.window;
      const type = p.type === 'keyUp' ? 'keyup' : 'keydown';
      (document.activeElement ?? document.body).dispatchEvent(new KeyboardEvent(type, {
        key: p.key, code: p.code, keyCode: p.windowsVirtualKeyCode, which: p.windowsVirtualKeyCode,
        shiftKey: (p.modifiers & 8) !== 0, bubbles: true, cancelable: true,
      }));
      return {};
    },

    'Input.dispatchMouseEvent': (p) => {
      const { document, MouseEvent } = dom.window;
      const type = { mouseMoved: 'mousemove', mousePressed: 'mousedown', mouseReleased: 'mouseup' }[p.type];
      (document.querySelector('canvas') ?? document.body).dispatchEvent(new MouseEvent(type, {
        clientX: p.x, clientY: p.y, buttons: p.buttons, bubbles: true, cancelable: true,
        button: { left: 0, middle: 1, right: 2 }[p.button] ?? 0,
      }));
      return {};
    },

    'Page.captureScreenshot': () => {
      const out = createCanvas(size.width, size.height);
      const ctx = out.getContext('2d');
      ctx.fillStyle = '#000';
      ctx.fillRect(0, 0, size.width, size.height);
      for (const c of dom.window.document.querySelectorAll('canvas')) {
        if (!c.width || !c.height) continue;

        const px = c.getContext('2d').getImageData(0, 0, c.width, c.height);
        const copy = ctx.createImageData(c.width, c.height);
        copy.data.set(px.data);
        ctx.putImageData(copy, 0, 0);
      }
      return { data: out.toBuffer('image/png').toString('base64') };
    },
  };

  ws.on('message', async (raw) => {
    const { id, sessionId, method, params } = JSON.parse(raw);
    const run = methods[method];
    if (!run) return send({ id, sessionId, error: { code: -32601, message: `'${method}' wasn't found` } });
    try {
      send({ id, sessionId, result: await run(params ?? {}) });
    } catch (e) {
      send({ id, sessionId, error: { code: -32000, message: String(e.message ?? e) } });
    }
  });
});
