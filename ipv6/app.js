import { siteKey, apiURL } from "./config.js";
import { connectionRows, createSender, readProbeResponse } from "./send.mjs";

const $ = (id) => document.getElementById(id);
const systemTheme = matchMedia("(prefers-color-scheme: dark)");
const toggle = $("theme-toggle");
let manualTheme;

function updateTheme() {
  const theme = manualTheme ?? (systemTheme.matches ? "dark" : "light");
  document.documentElement.dataset.theme = theme;
  const label = `Switch to ${theme === "dark" ? "light" : "dark"} mode`;
  toggle.setAttribute("aria-label", label);
  toggle.title = label;
}
toggle.onclick = () => {
  manualTheme =
    document.documentElement.dataset.theme === "dark" ? "light" : "dark";
  updateTheme();
};
systemTheme.addEventListener("change", updateTheme);
updateTheme();
toggle.hidden = false;

function activate(tab) {
  for (const button of tab.parentElement.children) {
    const active = button === tab;
    button.setAttribute("aria-selected", String(active));
    button.tabIndex = active ? 0 : -1;
    $(button.dataset.panel).hidden = !active;
  }
}
for (const list of document.querySelectorAll('[role="tablist"]')) {
  const tabs = [...list.children];
  for (const [i, tab] of tabs.entries()) {
    const panel = $(tab.dataset.panel);
    tab.id = "tab-" + panel.id;
    tab.setAttribute("role", "tab");
    tab.setAttribute("aria-controls", panel.id);
    panel.setAttribute("role", "tabpanel");
    panel.setAttribute("aria-labelledby", tab.id);
    tab.onclick = () => activate(tab);
    tab.onkeydown = (e) => {
      const next = {
        ArrowRight: i + 1,
        ArrowLeft: i - 1,
        Home: 0,
        End: tabs.length - 1,
      }[e.key];
      if (next === undefined) return;
      e.preventDefault();
      const target = tabs[(next + tabs.length) % tabs.length];
      activate(target);
      target.focus();
    };
  }
  activate(tabs[0]);
}
function addRow() {
  const row = document.createElement("div");
  row.className = "row";
  for (const name of ["Name", "Value"]) {
    const label = document.createElement("label");
    label.textContent = name;
    const input = document.createElement("input");
    input.autocomplete = "off";
    input.spellcheck = false;
    label.append(input);
    row.append(label);
  }
  const remove = $("remove-header").content.firstElementChild.cloneNode(true);
  remove.onclick = () => row.remove();
  row.append(remove);
  $("rows").append(row);
  return row;
}
$("headers").onclick = () => addRow().querySelector("input").focus();
addRow();

function getToken() {
  return new Promise((resolve, reject) => {
    if (!window.turnstile || !siteKey) {
      reject(
        Error("Verification is unavailable. Please reload and try again."),
      );
      return;
    }
    let widget;
    const finish = (fn, value) => {
      clearTimeout(timer);
      if (widget !== undefined) window.turnstile.remove(widget);
      fn(value);
    };
    const failed = () =>
      finish(reject, Error("Verification failed. Please retry."));
    const timer = setTimeout(failed, 30000);
    try {
      widget = window.turnstile.render("#captcha", {
        sitekey: siteKey,
        action: "ipv6_request",
        execution: "execute",
        callback: (value) => finish(resolve, value),
        "expired-callback": failed,
        "error-callback": failed,
      });
      window.turnstile.execute(widget);
    } catch {
      failed();
    }
  });
}
let fields = new Map();
let focusAfterSend;
const knownStatus = new Set(
  "100 101 102 103 200 201 202 203 204 205 206 207 208 226 300 301 302 303 304 307 308 400 401 402 403 404 405 406 407 408 409 410 411 412 413 414 415 416 417 418 421 422 423 424 425 426 428 429 431 451 500 501 502 503 504 505 506 507 508 510 511"
    .split(" ")
    .map(Number),
);
const send = createSender({
  begin() {
    $("request").classList.remove("request-failed");
    $("request-error").textContent = "";
    $("editor").disabled = true;
    $("send").disabled = true;
    $("response").hidden = true;
    $("connection-details").open = false;
    $("notice").classList.remove("sr-only");
    $("notice").textContent = "Sending request…";
    for (const id of [
      "summary",
      "peer",
      "addresses",
      "pairs",
      "preview",
      "preview-note",
    ])
      $(id).replaceChildren();
    document.querySelectorAll(".error").forEach((el) => el.remove());
    document.querySelectorAll("[aria-invalid]").forEach((el) => {
      el.removeAttribute("aria-invalid");
      el.removeAttribute("aria-describedby");
    });
    focusAfterSend = undefined;
  },
  token: getToken,
  async post(payload) {
    const res = await fetch(apiURL, {
      method: "POST",
      credentials: "omit",
      cache: "no-store",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
      signal: AbortSignal.timeout(40000),
    });
    return readProbeResponse(res);
  },
  success(r) {
    $("response").hidden = false;
    activate($("tab-result-body"));
    $("notice").classList.add("sr-only");
    $("notice").textContent = r.error
      ? ""
      : `Response received. HTTP ${r.status}.`;
    $("received").style.display = r.error ? "none" : "";
    $("response-title").textContent = !r.error
      ? "Response received"
      : r.status
        ? "Partial response"
        : "No HTTP response";
    if (r.error)
      $("request-error").textContent = `Probe failed: ${r.error.message}`;
    $("response-details").hidden = !r.status;
    if (r.status) {
      const link = document.createElement("a");
      link.href =
        "https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status" +
        (knownStatus.has(r.status) ? `/${r.status}` : "");
      link.textContent = `HTTP ${r.status}`;
      link.className = "http-status";
      link.dataset.family = String(Math.floor(r.status / 100));
      $("summary").append(link);
    }
    const timing = document.createElement("span");
    timing.textContent = `${r.elapsedMs} ms`;
    $("summary").append(timing);
    const rows = connectionRows(r);
    $("connection-details").hidden = rows.length < 2;
    for (const [i, [label, ip]] of rows.entries()) {
      const key = document.createElement("dt");
      key.textContent = label;
      const address = document.createElement("dd");
      address.textContent = ip;
      $(i === 0 ? "peer" : "addresses").append(key, address);
    }
    $("preview-note").textContent = [
      r.truncated && "Incomplete preview",
      r.encoding === "base64" && "Base64",
      !r.body && !r.truncated && "No response body",
    ]
      .filter(Boolean)
      .join(" · ");
    $("preview").textContent = r.body || "";
    for (const h of r.headers || []) {
      const k = document.createElement("dt"),
        v = document.createElement("dd");
      k.textContent = h.name;
      v.textContent = h.value;
      $("pairs").append(k, v);
    }
    if ($("summary").getBoundingClientRect().bottom > window.innerHeight) {
      $(r.error ? "request-error" : "response").scrollIntoView({
        block: "start",
      });
    }
  },
  failure(error) {
    $("notice").textContent = "";
    $("request").classList.add("request-failed");
    $("request-error").textContent = `Error: ${error.message}`;
    for (const [i, issue] of (error.issues || []).entries()) {
      const input = fields.get(issue.field);
      if (!input) continue;
      const detail = document.createElement("small");
      detail.id = `issue-${i}`;
      detail.className = "error";
      detail.textContent = issue.message;
      input.after(detail);
      input.setAttribute("aria-invalid", "true");
      input.setAttribute("aria-describedby", detail.id);
      focusAfterSend ??= input;
    }
  },
  end() {
    $("editor").disabled = false;
    $("send").disabled = false;
    if (focusAfterSend) {
      const panel = focusAfterSend.closest("[role=tabpanel]");
      if (panel) activate($("tab-" + panel.id));
      focusAfterSend.focus();
    }
  },
});
$("request").onsubmit = (e) => {
  e.preventDefault();
  if ($("send").disabled) return;
  fields = new Map(
    ["method", "url", "body", "headers", "timeoutSeconds"].map((k) => [
      k,
      $(k),
    ]),
  );
  const headers = [];
  for (const row of $("rows").children) {
    const [name, value] = row.querySelectorAll("input");
    if (!name.value && !value.value) continue;
    fields.set(`headers[${headers.length}].name`, name);
    fields.set(`headers[${headers.length}].value`, value);
    headers.push({ name: name.value, value: value.value });
  }
  const seconds = Number($("timeoutSeconds").value);
  void send({
    url: $("url").value,
    method: $("method").value,
    body: $("body").value,
    headers,
    timeoutSeconds: Number.isInteger(seconds) ? seconds : 0,
  });
};
