const form = document.querySelector("form");
const note = document.querySelector("#note");
const save = form.querySelector("button");
const statusLine = document.querySelector("#status");
const retry = document.querySelector("#retry");
const list = document.querySelector("ul");

function render(items) {
  list.replaceChildren(...items.slice(0, 20).map(text => {
    const row = document.createElement("li");
    row.textContent = text;
    return row;
  }));
}

async function load() {
  retry.hidden = true;
  save.disabled = true;
  statusLine.textContent = "Loading notes…";
  try {
    const response = await fetch("/api/notes");
    if (!response.ok) throw new Error();
    const items = await response.json();
    render(items);
    statusLine.textContent = items.length ? "" : "No notes yet. Write your first one above.";
    save.disabled = false;
  } catch {
    statusLine.textContent = "Couldn’t load your notes. Your draft is still here.";
    retry.hidden = false;
  }
}

form.addEventListener("submit", async event => {
  event.preventDefault();
  if (save.disabled) return;
  if (!note.value.trim()) {
    statusLine.textContent = "Enter a note before saving.";
    note.focus();
    return;
  }
  save.disabled = true;
  note.readOnly = true;
  statusLine.textContent = "Saving…";
  try {
    const response = await fetch("/api/notes", {
      method: "POST",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify({text: note.value})
    });
    if (!response.ok) throw new Error();
    const saved = await response.json();
    render([saved.text, ...Array.from(list.children, row => row.textContent)]);
    note.value = "";
    save.disabled = false;
    statusLine.textContent = "Saved to PostgreSQL.";
  } catch {
    statusLine.textContent = "Couldn’t confirm the save. Check cookies and reload notes before retrying.";
    retry.hidden = false;
  } finally {
    note.readOnly = false;
    note.focus();
  }
});
retry.addEventListener("click", load);
load();
