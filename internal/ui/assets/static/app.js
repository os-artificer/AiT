var catalogTools = [];
var selectedTool = "";
var groupOrder = [
  "json",
  "yaml",
  "hex",
  "bin",
  "oct",
  "url",
  "base64",
  "base32",
  "base16",
  "base8",
  "base2",
  "base64url"
];
var formatDisplayNames = {
  json: "JSON",
  yaml: "YAML",
  hex: "Hex",
  bin: "Binary",
  oct: "Octal",
  url: "URL",
  base64: "Base64",
  base32: "Base32",
  base16: "Base16",
  base8: "Base8",
  base2: "Base2",
  base64url: "Base64URL"
};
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
  const first = firstToolSpec(selectedTool);
  if (first) {
    history.pushState({}, "", "/tools/" + encodeURIComponent(first.tool) + "/" + encodeURIComponent(first.id));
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
  const current = currentRoute();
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
  const formatSpecs = [];
  const otherSpecs = [];
  for (const spec of specs) {
    const group = spec.group || "";
    if (!groups[group]) {
      groups[group] = true;
      order.push(group);
    }
    if (actionName(spec.id) === "format") {
      formatSpecs.push(spec);
      continue;
    }
    if (!hasCodecGroup(selectedTool, group)) {
      otherSpecs.push(spec);
    }
  }
  const codecGroups = [];
  for (const group of orderedGroups(groupsFromList(order))) {
    if (hasCodecGroup(selectedTool, group)) {
      codecGroups.push(group);
    }
  }
  appendNavSection(root, "Format", formatSpecs, current, capabilityLink);
  if (codecGroups.length > 0) {
    const heading = document.createElement("h2");
    heading.className = "group";
    heading.textContent = "Encode / Decode";
    root.appendChild(heading);
    for (const group of codecGroups) {
      root.appendChild(codecLink(selectedTool, group, current));
    }
  }
  for (const spec of otherSpecs) {
    root.appendChild(capabilityLink(spec, current));
  }
}

function appendNavSection(root, title, specs, current, makeLink) {
  if (specs.length === 0) {
    return;
  }
  const heading = document.createElement("h2");
  heading.className = "group";
  heading.textContent = title;
  root.appendChild(heading);
  for (const spec of specs) {
    root.appendChild(makeLink(spec, current));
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
  const active = spec.tool === current.tool && spec.id === current.id;
  link.className = "tool-link" + (active ? " is-active" : "");
  link.href = "/tools/" + encodeURIComponent(spec.tool) + "/" + encodeURIComponent(spec.id);
  link.addEventListener("click", onNavClick);
  const title = document.createElement("span");
  title.className = "tool-title";
  title.textContent = formatDisplayName(spec.group || spec.title || spec.id);
  link.appendChild(title);
  return link;
}

function codecLink(toolName, group, current) {
  const link = document.createElement("a");
  const active = toolName === current.tool && codecRouteActive(group, current.id);
  link.className = "tool-link" + (active ? " is-active" : "");
  link.href = "/tools/" + encodeURIComponent(toolName) + "/" + encodeURIComponent(group);
  link.addEventListener("click", onNavClick);
  const title = document.createElement("span");
  title.className = "tool-title";
  title.textContent = formatDisplayName(group);
  link.appendChild(title);
  return link;
}

function codecRouteActive(group, id) {
  return id === group || id === group + ".encode" || id === group + ".decode";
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

function firstToolSpec(name) {
  const specs = (catalogTools || []).filter(function (spec) {
    return spec.tool === name;
  }).sort(compareActions);
  return specs.length ? specs[0] : null;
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
  const route = currentRoute();
  document.getElementById("page-path").textContent = location.pathname;
  if (route.tool) {
    selectedTool = route.tool;
  }
  renderToolSelect();
  renderNav();
  if (!route.id) {
    showHome();
    return;
  }
  await showTool(route);
}

function currentRoute() {
  const parts = String(location.pathname || "").split("/");
  if (parts.length !== 4 || parts[0] !== "" || parts[1] !== "tools" || !parts[2] || !parts[3]) {
    return { tool: "", id: "" };
  }
  return {
    tool: decodeURIComponent(parts[2]),
    id: decodeURIComponent(parts[3]),
  };
}

function currentGroup() {
  return currentRoute().tool;
}

function findSpec(toolName, id) {
  if (!Array.isArray(catalogTools)) {
    return null;
  }
  for (const spec of catalogTools) {
    if (spec.tool === toolName && spec.id === id) {
      return spec;
    }
  }
  return null;
}

function hasCodecGroup(toolName, group) {
  return Boolean(findSpec(toolName, group + ".encode") && findSpec(toolName, group + ".decode"));
}

function codecPage(route) {
  const spec = findSpec(route.tool, route.id);
  if (spec && (actionName(spec.id) === "encode" || actionName(spec.id) === "decode") && hasCodecGroup(spec.tool, spec.group)) {
    return { tool: spec.tool, group: spec.group };
  }
  if (hasCodecGroup(route.tool, route.id)) {
    return { tool: route.tool, group: route.id };
  }
  return null;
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

async function showTool(route) {
  document.getElementById("home-panel").hidden = true;
  document.getElementById("tool-panel").hidden = false;
  const codec = codecPage(route);
  if (codec) {
    showCodec(codec);
    return;
  }
  const spec = findSpec(route.tool, route.id);
  if (!spec) {
    document.getElementById("title").textContent = "Unknown tool";
    document.getElementById("description").textContent = "";
    document.getElementById("tool-form").innerHTML = "";
    document.getElementById("codec-panel").hidden = true;
    document.getElementById("result").hidden = false;
    document.getElementById("result").textContent = "";
    return;
  }
  selectedTool = spec.tool || currentGroup();
  renderToolSelect();
  renderNav();
  document.title = selectedTool + " · " + capabilityTitle(spec);
  document.getElementById("title").textContent = capabilityTitle(spec);
  document.getElementById("description").textContent = spec.description || "";
  document.getElementById("codec-panel").hidden = true;
  document.getElementById("result").hidden = false;
  const form = document.getElementById("tool-form");
  form.hidden = false;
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
      const body = await readJSON("/api/v1/tools/" + encodeURIComponent(spec.id) + "/run", {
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

function showCodec(page) {
  selectedTool = page.tool || currentGroup();
  renderToolSelect();
  renderNav();
  const href = "/tools/" + encodeURIComponent(page.tool) + "/" + encodeURIComponent(page.group);
  if (location.pathname !== href) {
    history.replaceState({}, "", href);
    document.getElementById("page-path").textContent = location.pathname;
  }
  document.title = selectedTool + " · " + formatDisplayName(page.group);
  document.getElementById("title").textContent = formatDisplayName(page.group);
  document.getElementById("description").textContent = "Encode or decode on this page. The two sides convert into each other.";
  document.getElementById("tool-form").hidden = true;
  document.getElementById("tool-form").innerHTML = "";
  document.getElementById("result").hidden = true;
  document.getElementById("result").textContent = "";
  document.getElementById("codec-panel").hidden = false;
  document.getElementById("codec-plain").value = "";
  document.getElementById("codec-encoded").value = "";
  setCodecError("");
  renderCodecModes(page);
  bindCodecActions(page);
}

function renderCodecModes(page) {
  const root = document.getElementById("codec-modes");
  root.innerHTML = "";
  appendCodecMode(root, findSpec(page.tool, page.group + ".encode"), "codec-encode-mode", "Encode Mode");
  appendCodecMode(root, findSpec(page.tool, page.group + ".decode"), "codec-decode-mode", "Decode Mode");
}

function appendCodecMode(root, spec, id, labelText) {
  const field = modeField(spec);
  if (!field) {
    return;
  }
  const label = document.createElement("label");
  label.className = "field";
  label.textContent = labelText;
  label.htmlFor = id;
  root.appendChild(label);
  const select = renderField(field);
  select.id = id;
  root.appendChild(select);
}

function modeField(spec) {
  if (!spec || !Array.isArray(spec.fields)) {
    return null;
  }
  for (const field of spec.fields) {
    if (field.name === "mode") {
      return field;
    }
  }
  return null;
}

function bindCodecActions(page) {
  document.getElementById("codec-encode").onclick = function () {
    runCodec(page, "encode");
  };
  document.getElementById("codec-decode").onclick = function () {
    runCodec(page, "decode");
  };
  document.getElementById("codec-swap").onclick = swapCodec;
  document.getElementById("codec-clear").onclick = clearCodec;
}

function swapCodec() {
  const plain = document.getElementById("codec-plain");
  const encoded = document.getElementById("codec-encoded");
  const value = plain.value;
  plain.value = encoded.value;
  encoded.value = value;
  setCodecError("");
}

function clearCodec() {
  document.getElementById("codec-plain").value = "";
  document.getElementById("codec-encoded").value = "";
  setCodecError("");
}

async function runCodec(page, action) {
  const encodeBtn = document.getElementById("codec-encode");
  const decodeBtn = document.getElementById("codec-decode");
  if (encodeBtn.disabled || decodeBtn.disabled) {
    return;
  }
  const spec = findSpec(page.tool, page.group + "." + action);
  if (!spec) {
    setCodecError("Unknown tool");
    return;
  }
  const source = action === "encode" ? document.getElementById("codec-plain") : document.getElementById("codec-encoded");
  const target = action === "encode" ? document.getElementById("codec-encoded") : document.getElementById("codec-plain");
  const payload = { input: source.value };
  const mode = document.getElementById(action === "encode" ? "codec-encode-mode" : "codec-decode-mode");
  if (mode) {
    payload.mode = mode.value;
  }
  encodeBtn.disabled = true;
  decodeBtn.disabled = true;
  setCodecError("");
  try {
    const body = await readJSON("/api/v1/tools/" + encodeURIComponent(spec.id) + "/run", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    if (body && body.error) {
      setCodecError(String(body.error));
    } else {
      target.value = formatResult(body);
    }
  } catch (err) {
    setCodecError("The request failed. Try again.");
  }
  encodeBtn.disabled = false;
  decodeBtn.disabled = false;
}

function setCodecError(text) {
  const el = document.getElementById("codec-error");
  el.hidden = !text;
  el.textContent = text || "";
}

function capabilityTitle(spec) {
  const action = titleCaseWords(spec.title || "");
  if (spec.group) {
    return formatDisplayName(spec.group) + " " + action;
  }
  return spec.tool || action;
}

function formatDisplayName(name) {
  const key = String(name || "");
  if (Object.prototype.hasOwnProperty.call(formatDisplayNames, key)) {
    return formatDisplayNames[key];
  }
  return key;
}

function titleCaseWords(text) {
  return String(text || "").toLowerCase().replace(/\b[a-z]/g, function (ch) {
    return ch.toUpperCase();
  });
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
    area.wrap = "soft";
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
