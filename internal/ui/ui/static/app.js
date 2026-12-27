var catalogTools = [];
var selectedTool = "";
var groupOrder = [
  "json",
  "yaml",
  "base64",
  "hex",
  "url",
  "base64url",
  "base16",
  "base32",
  "bin",
  "base2",
  "oct",
  "base8"
];
var actionOrder = ["encode", "decode", "format"];

async function bootShell() {
  document.getElementById("tool-select").addEventListener("change", onToolSelect);
  window.addEventListener("popstate", renderRoute);
  try {
    catalogTools = await readJSON("/api/v1/tools");
    if (!Array.isArray(catalogTools)) {
      throw new Error("catalog");
    }
  } catch (err) {
    catalogTools = [];
    showHome();
    document.getElementById("home-copy").textContent = "Could not load the tool list. Refresh and try again.";
    return;
  }
  await renderRoute();
}

async function readJSON(url, options) {
  const res = await fetch(url, options);
  const text = await res.text();
  let body = null;
  if (text) {
    try {
      body = JSON.parse(text);
    } catch (err) {
      throw new Error("invalid json");
    }
  }
  if (!res.ok) {
    if (body && typeof body === "object" && body.error) {
      return body;
    }
    throw new Error("request failed");
  }
  return body;
}

function onToolSelect() {
  selectedTool = document.getElementById("tool-select").value;
  const first = firstToolID(selectedTool);
  if (first) {
    history.pushState({}, "", "/tools/" + encodeURIComponent(first));
  } else {
    history.pushState({}, "", "/");
  }
  renderRoute();
}

function renderToolSelect() {
  const select = document.getElementById("tool-select");
  const names = visibleToolNames();
  const current = currentGroup() || selectedTool;
  select.innerHTML = "";
  if (names.length === 0) {
    const opt = document.createElement("option");
    opt.value = "";
    opt.textContent = "No tools";
    select.appendChild(opt);
    select.disabled = true;
    return;
  }
  select.disabled = false;
  if (names.indexOf(current) !== -1) {
    selectedTool = current;
  } else if (names.indexOf(selectedTool) === -1) {
    selectedTool = names[0];
  }
  for (const name of names) {
    const opt = document.createElement("option");
    opt.value = name;
    opt.textContent = name;
    if (name === selectedTool) {
      opt.selected = true;
    }
    select.appendChild(opt);
  }
}

function renderNav() {
  const root = document.getElementById("tool-nav");
  const current = currentToolID();
  root.innerHTML = "";
  if (!Array.isArray(catalogTools) || catalogTools.length === 0) {
    root.textContent = "No tools registered.";
    return;
  }
  const specs = catalogTools.filter(function (spec) {
    return spec.tool === selectedTool;
  }).sort(compareActions);
  if (specs.length === 0) {
    root.textContent = "No capabilities for this tool.";
    return;
  }
  const groups = {};
  const order = [];
  for (const spec of specs) {
    const group = spec.group || "";
    if (!groups[group]) {
      groups[group] = [];
      order.push(group);
    }
    groups[group].push(spec);
  }
  const names = orderedGroups(groupsFromList(order));
  for (const group of names) {
    if (group) {
      const heading = document.createElement("h2");
      heading.className = "group";
      heading.textContent = group;
      root.appendChild(heading);
    }
    for (const spec of groups[group]) {
      root.appendChild(capabilityLink(spec, current));
    }
  }
}

function groupsFromList(order) {
  const present = {};
  for (const group of order) {
    present[group] = true;
  }
  return present;
}

function capabilityLink(spec, current) {
  const link = document.createElement("a");
  link.className = "tool-link" + (spec.id === current ? " is-active" : "");
  link.href = "/tools/" + encodeURIComponent(spec.id);
  link.addEventListener("click", onNavClick);
  const title = document.createElement("span");
  title.className = "tool-title";
  title.textContent = spec.title;
  const id = document.createElement("span");
  id.className = "tool-id";
  id.textContent = spec.id;
  link.appendChild(title);
  link.appendChild(id);
  return link;
}

function visibleToolNames() {
  const present = {};
  if (!Array.isArray(catalogTools)) {
    return [];
  }
  for (const spec of catalogTools) {
    const name = spec.tool || "";
    if (!name) {
      continue;
    }
    present[name] = true;
  }
  return orderedPlugins(present);
}

function orderedPlugins(present) {
  const names = [];
  if (present.coder) {
    names.push("coder");
  }
  const extra = Object.keys(present).sort();
  for (const name of extra) {
    if (names.indexOf(name) === -1) {
      names.push(name);
    }
  }
  return names;
}

function orderedGroups(groups) {
  const names = [];
  for (const group of groupOrder) {
    if (groups[group]) {
      names.push(group);
    }
  }
  const extra = Object.keys(groups).sort();
  for (const group of extra) {
    if (names.indexOf(group) === -1) {
      names.push(group);
    }
  }
  return names;
}

function firstToolID(name) {
  const specs = (catalogTools || []).filter(function (spec) {
    return spec.tool === name;
  }).sort(compareActions);
  return specs.length ? specs[0].id : "";
}

function compareActions(a, b) {
  const ag = groupOrder.indexOf(a.group || "");
  const bg = groupOrder.indexOf(b.group || "");
  const aRank = ag === -1 ? groupOrder.length : ag;
  const bRank = bg === -1 ? groupOrder.length : bg;
  if (aRank !== bRank) {
    return aRank - bRank;
  }
  const ai = actionOrder.indexOf(actionName(a.id));
  const bi = actionOrder.indexOf(actionName(b.id));
  if (ai !== bi) {
    return ai - bi;
  }
  return String(a.id).localeCompare(String(b.id));
}

function actionName(id) {
  const parts = String(id || "").split(".");
  return parts.length > 1 ? parts[1] : "";
}

function onNavClick(event) {
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) {
    return;
  }
  event.preventDefault();
  const href = event.currentTarget.getAttribute("href");
  history.pushState({}, "", href);
  renderRoute();
}

async function renderRoute() {
  const id = currentToolID();
  document.getElementById("page-path").textContent = location.pathname;
  if (id) {
    selectedTool = groupFromID(id) || selectedTool;
  }
  renderToolSelect();
  renderNav();
  if (!id) {
    showHome();
    return;
  }
  await showTool(id);
}

function currentToolID() {
  if (location.pathname.indexOf("/tools/") !== 0) {
    return "";
  }
  return decodeURIComponent(location.pathname.replace(/^\/tools\//, ""));
}

function groupFromID(id) {
  if (!Array.isArray(catalogTools)) {
    return "";
  }
  for (const spec of catalogTools) {
    if (spec.id === id && spec.tool) {
      return spec.tool;
    }
  }
  return "";
}

function currentGroup() {
  return groupFromID(currentToolID());
}

function showHome() {
  document.getElementById("home-panel").hidden = false;
  document.getElementById("tool-panel").hidden = true;
  const title = selectedTool || "coder";
  document.getElementById("home-title").textContent = title;
  document.title = title;
  const copy = document.getElementById("home-copy");
  if (!Array.isArray(catalogTools) || catalogTools.length === 0) {
    copy.textContent = "Install aitcoder, then restart aitui serve.";
    return;
  }
  copy.textContent = "Select a tool above. The list below shows that tool's capabilities.";
}

async function showTool(id) {
  document.getElementById("home-panel").hidden = true;
  document.getElementById("tool-panel").hidden = false;
  let spec;
  try {
    spec = await readJSON("/api/v1/tools/" + encodeURIComponent(id));
  } catch (err) {
    document.getElementById("title").textContent = "Could not load this tool";
    document.getElementById("description").textContent = "";
    document.getElementById("tool-form").innerHTML = "";
    document.getElementById("result").textContent = "Refresh and try again.";
    return;
  }
  if (!spec || spec.error) {
    document.getElementById("title").textContent = "Unknown tool";
    document.getElementById("description").textContent = "";
    document.getElementById("tool-form").innerHTML = "";
    document.getElementById("result").textContent = spec && spec.error ? String(spec.error) : "";
    return;
  }
  selectedTool = spec.tool || currentGroup();
  renderToolSelect();
  renderNav();
  document.title = selectedTool + " · " + (spec.title || id);
  document.getElementById("title").textContent = capabilityTitle(spec);
  document.getElementById("description").textContent = spec.description || "";
  const form = document.getElementById("tool-form");
  form.innerHTML = "";
  document.getElementById("result").textContent = "";
  for (const field of spec.fields || []) {
    const label = document.createElement("label");
    label.className = "field";
    label.textContent = field.label || field.name;
    label.htmlFor = field.name;
    form.appendChild(label);
    form.appendChild(renderField(field));
  }
  const button = document.createElement("button");
  button.type = "submit";
  button.textContent = "Run";
  form.appendChild(button);
  form.onsubmit = async function (event) {
    event.preventDefault();
    if (button.disabled) {
      return;
    }
    const payload = {};
    for (const field of spec.fields || []) {
      const el = document.getElementById(field.name);
      payload[field.name] = el ? el.value : "";
    }
    button.disabled = true;
    try {
      const body = await readJSON("/api/v1/tools/" + encodeURIComponent(id) + "/run", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      document.getElementById("result").textContent = formatResult(body);
    } catch (err) {
      document.getElementById("result").textContent = "The request failed. Try again.";
    }
    button.disabled = false;
  };
}

function capabilityTitle(spec) {
  const action = String(spec.title || "").toLowerCase();
  if (spec.group) {
    return spec.group + " " + action;
  }
  return spec.tool || action;
}

function formatResult(body) {
  if (!body || typeof body !== "object") {
    return String(body || "");
  }
  if (body.error) {
    return String(body.error);
  }
  const parts = [];
  if (body.stdout) {
    parts.push(String(body.stdout).replace(/\s+$/, ""));
  }
  if (body.stdout_hex) {
    parts.push(String(body.stdout_hex));
  }
  if (body.truncated) {
    parts.push("[output truncated]");
  }
  if (parts.length === 0) {
    return "(no output)";
  }
  return parts.join("\n");
}

function renderField(field) {
  if (field.type === "select") {
    const select = document.createElement("select");
    select.id = field.name;
    select.name = field.name;
    for (const option of field.options || []) {
      const opt = document.createElement("option");
      opt.value = option;
      opt.textContent = option;
      if (option === field.default) {
        opt.selected = true;
      }
      select.appendChild(opt);
    }
    return select;
  }
  if (field.type === "textarea") {
    const area = document.createElement("textarea");
    area.id = field.name;
    area.name = field.name;
    area.rows = 8;
    if (field.default) {
      area.value = field.default;
    }
    if (field.required) {
      area.required = true;
    }
    return area;
  }
  const input = document.createElement("input");
  input.id = field.name;
  input.name = field.name;
  input.type = "text";
  if (field.default) {
    input.value = field.default;
  }
  if (field.required) {
    input.required = true;
  }
  return input;
}

bootShell();
