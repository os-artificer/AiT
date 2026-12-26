var catalogTools = [];

async function bootShell() {
  const res = await fetch("/api/v1/tools");
  catalogTools = await res.json();
  renderNav();
  document.getElementById("tool-filter").addEventListener("input", renderNav);
  document.getElementById("brand-link").addEventListener("click", onNavClick);
  window.addEventListener("popstate", renderRoute);
  await renderRoute();
}

function renderNav() {
  const root = document.getElementById("tool-nav");
  const query = document.getElementById("tool-filter").value.trim().toLowerCase();
  const current = currentToolID();
  root.innerHTML = "";
  if (!Array.isArray(catalogTools) || catalogTools.length === 0) {
    root.textContent = "No tools registered.";
    return;
  }
  const groups = {};
  for (const spec of catalogTools) {
    const hay = ((spec.title || "") + " " + (spec.id || "")).toLowerCase();
    if (query && hay.indexOf(query) === -1) {
      continue;
    }
    if (!groups[spec.kind]) {
      groups[spec.kind] = [];
    }
    groups[spec.kind].push(spec);
  }
  const kinds = Object.keys(groups).sort();
  if (kinds.length === 0) {
    root.textContent = "No tools match this filter.";
    return;
  }
  for (const kind of kinds) {
    const heading = document.createElement("h2");
    heading.className = "kind";
    heading.textContent = kind;
    root.appendChild(heading);
    for (const spec of groups[kind]) {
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
      root.appendChild(link);
    }
  }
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

function showHome() {
  document.getElementById("home-panel").hidden = false;
  document.getElementById("tool-panel").hidden = true;
  document.title = "AiT Online Tools";
}

async function showTool(id) {
  document.getElementById("home-panel").hidden = true;
  document.getElementById("tool-panel").hidden = false;
  const res = await fetch("/api/v1/tools/" + encodeURIComponent(id));
  if (!res.ok) {
    document.getElementById("title").textContent = "Unknown tool";
    document.getElementById("description").textContent = "";
    document.getElementById("tool-form").innerHTML = "";
    document.getElementById("result").textContent = "";
    return;
  }
  const spec = await res.json();
  document.title = spec.title + " · AiT Online Tools";
  document.getElementById("title").textContent = spec.title;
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
    const payload = {};
    for (const field of spec.fields || []) {
      const el = document.getElementById(field.name);
      payload[field.name] = el ? el.value : "";
    }
    const run = await fetch("/api/v1/tools/" + encodeURIComponent(id) + "/run", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    const body = await run.json();
    document.getElementById("result").textContent = formatResult(body);
  };
}

function formatResult(body) {
  if (!body || typeof body !== "object") {
    return String(body || "");
  }
  if (body.error && body.stdout === undefined && body.stderr === undefined) {
    return String(body.error);
  }
  const parts = [];
  if (body.stdout) {
    parts.push(String(body.stdout).replace(/\s+$/, ""));
  }
  if (body.stderr) {
    parts.push(String(body.stderr).replace(/\s+$/, ""));
  }
  if (body.truncated) {
    parts.push("[output truncated]");
  }
  if (body.error) {
    parts.push(String(body.error));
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
