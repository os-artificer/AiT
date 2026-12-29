"use strict";

const base = process.argv[2];
const scenario = process.argv[3];

function El(tag) {
  this.tagName = String(tag || "div").toUpperCase();
  this.children = [];
  this.attrs = {};
  this.listeners = {};
  this.style = {};
  this.hidden = false;
  this.disabled = false;
  this.value = "";
  this.textContent = "";
  this.className = "";
  this.id = "";
  this.type = "";
  this.required = false;
  this.rows = 0;
  this.htmlFor = "";
  this.name = "";
  this.options = [];
  this.selected = false;
  this.onsubmit = null;
}

El.prototype.appendChild = function (child) {
  this.children.push(child);
  if (this.tagName === "SELECT") {
    this.options.push(child);
    if (child.selected) {
      this.value = child.value;
    }
  }
  return child;
};

El.prototype.addEventListener = function (name, fn) {
  if (!this.listeners[name]) {
    this.listeners[name] = [];
  }
  this.listeners[name].push(fn);
};

El.prototype.getAttribute = function (name) {
  return this.attrs[name] || "";
};

El.prototype.setAttribute = function (name, value) {
  this.attrs[name] = String(value);
};

Object.defineProperty(El.prototype, "innerHTML", {
  get: function () {
    return this._html || "";
  },
  set: function (value) {
    this._html = String(value);
    this.children = [];
    this.options = [];
    this.textContent = "";
  },
});

const ids = {};
const created = [];
function add(id, tag) {
  const el = new El(tag);
  el.id = id;
  ids[id] = el;
  created.push(el);
  return el;
}

function findById(id) {
  if (ids[id]) {
    return ids[id];
  }
  for (const el of created) {
    if (el.id === id) {
      return el;
    }
  }
  return null;
}

add("tool-select", "select");
add("tool-nav", "nav");
add("page-path", "p");
add("home-panel", "div");
add("home-title", "h1");
add("home-copy", "p");
add("tool-panel", "div");
add("title", "h1");
add("description", "p");
add("tool-form", "form");
add("codec-panel", "div");
add("codec-plain", "textarea");
add("codec-encoded", "textarea");
add("codec-modes", "div");
add("codec-encode", "button");
add("codec-decode", "button");
add("codec-swap", "button");
add("codec-clear", "button");
add("codec-error", "p");
add("result", "pre");

global.document = {
  title: "coder",
  getElementById: function (id) {
    return findById(id);
  },
  createElement: function (tag) {
    const el = new El(tag);
    created.push(el);
    return el;
  },
};

global.window = {
  listeners: {},
  addEventListener: function (name, fn) {
    if (!this.listeners[name]) {
      this.listeners[name] = [];
    }
    this.listeners[name].push(fn);
  },
  removeEventListener: function () {},
};

global.history = {
  pushState: function (_state, _title, url) {
    global.location.pathname = String(url);
  },
  replaceState: function (_state, _title, url) {
    global.location.pathname = String(url);
  },
};

global.location = { pathname: scenario === "run-once" ? "/tools/img/img" : "/" };

const nativeFetch = global.fetch;
let runCalls = 0;
let releaseRun = function () {};
const runHold = new Promise(function (resolve) {
  releaseRun = resolve;
});
global.fetch = async function (url, options) {
  const path = String(url);
  if (path.indexOf("/run") !== -1) {
    runCalls += 1;
    await runHold;
  }
  if (scenario === "catalog-fail" && path === "/api/v1/tools") {
    return {
      ok: false,
      text: async function () {
        return "nope";
      },
    };
  }
  if (scenario === "catalog-bad-json" && path === "/api/v1/tools") {
    return {
      ok: true,
      text: async function () {
        return "{";
      },
    };
  }
  const target = path.indexOf("http") === 0 ? path : base + path;
  return nativeFetch(target, options);
};

function sleep(ms) {
  return new Promise(function (resolve) {
    setTimeout(resolve, ms);
  });
}

async function waitFor(check, label) {
  const deadline = Date.now() + 2000;
  while (Date.now() < deadline) {
    if (check()) {
      return;
    }
    await sleep(10);
  }
  throw new Error("timeout waiting for " + label);
}

async function loadApp() {
  const res = await nativeFetch(base + "/static/app.js");
  const src = await res.text();
  eval(src);
}

async function main() {
  await loadApp();
  if (scenario === "catalog-fail" || scenario === "catalog-bad-json") {
    await waitFor(function () {
      return document.getElementById("home-copy").textContent ===
        "Could not load the tool list. Refresh and try again.";
    }, "catalog failure copy");
    return;
  }
  if (scenario === "run-once") {
    await waitFor(function () {
      return typeof document.getElementById("tool-form").onsubmit === "function";
    }, "submit handler");
    const form = document.getElementById("tool-form");
    const first = form.onsubmit({ preventDefault: function () {} });
    const second = form.onsubmit({ preventDefault: function () {} });
    await waitFor(function () {
      return runCalls >= 1;
    }, "run request");
    if (runCalls !== 1) {
      throw new Error("runCalls=" + runCalls);
    }
    releaseRun();
    await Promise.all([first, second]);
    if (runCalls !== 1) {
      throw new Error("runCalls=" + runCalls);
    }
    return;
  }
  throw new Error("unknown scenario " + scenario);
}

main().catch(function (err) {
  console.error(err && err.stack ? err.stack : err);
  process.exit(1);
});
