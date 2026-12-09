"use strict";

const docsCard = document.getElementById("docs");
const refreshButton = document.getElementById("refresh");
const tabsEl = document.getElementById("tabs");
const panel = document.getElementById("doc-panel");
const countsEl = document.getElementById("doc-counts");
const updatedEl = document.getElementById("doc-updated");
const metaSep = document.getElementById("meta-sep");
const rawEl = document.getElementById("doc-raw");
const milestoneList = document.getElementById("milestone-list");
const milestoneEmpty = document.getElementById("milestone-empty");

const state = { report: null };

function setMeta(counts, updated, rawURL) {
  countsEl.textContent = counts;
  updatedEl.textContent = updated;
  metaSep.hidden = !(counts || updated);
  if (rawURL) {
    rawEl.href = rawURL;
    rawEl.hidden = false;
  } else {
    rawEl.removeAttribute("href");
    rawEl.hidden = true;
  }
}

function setPanelState(message, role) {
  panel.replaceChildren();
  const p = document.createElement("p");
  p.className = "state";
  if (role) p.setAttribute("role", role);
  p.textContent = message;
  panel.append(p);
}

function formatDate(value) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat(undefined, {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

function renderMilestones(milestones) {
  milestoneList.replaceChildren();
  if (!milestones.length) {
    milestoneEmpty.hidden = false;
    return;
  }
  milestoneEmpty.hidden = true;
  for (const milestone of milestones) {
    const item = document.createElement("li");
    item.className = "milestone";

    const status = document.createElement("span");
    status.className = "status " + (milestone.done ? "done" : "open");
    status.textContent = milestone.done ? "DONE" : "OPEN";

    const label = document.createElement("span");
    label.className = "milestone-label";
    label.textContent = milestone.label;

    item.append(status, label);
    milestoneList.append(item);
  }
}

function renderTabs(docs) {
  tabsEl.replaceChildren();
  for (const doc of docs) {
    const tab = document.createElement("button");
    tab.type = "button";
    tab.className = "tab";
    tab.id = "tab-" + doc.key;
    tab.setAttribute("role", "tab");
    tab.setAttribute("aria-controls", "doc-panel");
    tab.setAttribute("aria-selected", "false");
    tab.tabIndex = -1;
    tab.textContent = doc.label;
    tab.addEventListener("click", () => activate(doc.key, true));
    tabsEl.append(tab);
  }
}

function activate(key, updateHash) {
  if (!state.report) return;
  const doc = state.report.docs.find((item) => item.key === key);
  if (!doc) return;

  for (const tab of tabsEl.querySelectorAll('[role="tab"]')) {
    const selected = tab.id === "tab-" + key;
    tab.setAttribute("aria-selected", selected ? "true" : "false");
    tab.tabIndex = selected ? 0 : -1;
  }

  panel.innerHTML = doc.html;
  panel.setAttribute("aria-labelledby", "tab-" + key);

  const total = doc.total || 0;
  const checked = doc.checked || 0;
  const noun = total === 1 ? "checkbox" : "checkboxes";
  setMeta(
    total === 0 ? "No checkboxes" : checked + " of " + total + " " + noun,
    doc.updated ? "Updated " + formatDate(doc.updated) : "Update time unavailable",
    doc.rawURL
  );

  if (updateHash) {
    history.replaceState(null, "", "#" + key);
  }
}

function showError(error) {
  state.report = null;
  renderTabs([]);
  milestoneList.replaceChildren();
  milestoneEmpty.hidden = false;
  setMeta("", "", null);
  setPanelState(
    "Could not load engineering progress (" + error.message + "). Run make progress and serve the web directory over HTTP, then retry.",
    "alert"
  );
  const retry = document.createElement("button");
  retry.type = "button";
  retry.className = "button";
  retry.textContent = "Retry";
  retry.addEventListener("click", () => load(true));
  panel.append(retry);
}

async function load(bustCache) {
  docsCard.setAttribute("aria-busy", "true");
  refreshButton.disabled = true;
  setPanelState("Loading engineering documents…", "status");
  milestoneList.replaceChildren();
  milestoneEmpty.hidden = true;

  try {
    const url = "progress-data.json" + (bustCache ? "?v=" + Date.now() : "");
    const response = await fetch(url, { cache: "no-store" });
    if (!response.ok) throw new Error("HTTP " + response.status);
    const data = await response.json();
    if (!data || !Array.isArray(data.docs)) throw new Error("malformed progress-data.json");

    state.report = data;
    renderMilestones(Array.isArray(data.milestones) ? data.milestones : []);

    if (data.docs.length === 0) {
      renderTabs([]);
      setMeta("", "", null);
      setPanelState("No engineering documents were published. Run make progress, then refresh.", "status");
      return;
    }

    renderTabs(data.docs);
    const fromHash = location.hash.slice(1);
    const initial = data.docs.some((doc) => doc.key === fromHash) ? fromHash : data.docs[0].key;
    activate(initial, false);
  } catch (error) {
    showError(error);
  } finally {
    docsCard.removeAttribute("aria-busy");
    refreshButton.disabled = false;
  }
}

tabsEl.addEventListener("keydown", (event) => {
  const tab = event.target.closest('[role="tab"]');
  if (!tab) return;
  const tabs = Array.from(tabsEl.querySelectorAll('[role="tab"]'));
  const index = tabs.indexOf(tab);
  let next = -1;

  switch (event.key) {
    case "ArrowRight":
      next = (index + 1) % tabs.length;
      break;
    case "ArrowLeft":
      next = (index - 1 + tabs.length) % tabs.length;
      break;
    case "Home":
      next = 0;
      break;
    case "End":
      next = tabs.length - 1;
      break;
    default:
      return;
  }

  event.preventDefault();
  tabs[next].focus();
  activate(tabs[next].id.replace("tab-", ""), true);
});

window.addEventListener("hashchange", () => {
  if (!state.report) return;
  const key = location.hash.slice(1);
  if (state.report.docs.some((doc) => doc.key === key)) {
    activate(key, false);
  }
});

refreshButton.addEventListener("click", () => load(true));

load(false);
