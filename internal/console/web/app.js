const form = document.querySelector("form");
const title = document.querySelector("#name");
const save = form.querySelector("button");
const retry = document.querySelector("#retry");
const list = document.querySelector("ul");
const message = document.querySelector("[role=status]");
let pending;

function render(projects) {
  list.replaceChildren();
  if (!projects.length) {
    list.textContent = "No saved projects yet.";
    return;
  }
  for (const project of projects) {
    const row = document.createElement("li");
    const label = document.createElement("strong");
    label.textContent = project.name;
    const slug = document.createElement("code");
    slug.textContent = project.slug;
    row.append(label, " · Draft", slug);
    list.append(row);
  }
}

async function load(saved = false) {
  retry.hidden = true;
  save.disabled = true;
  try {
    const response = await fetch("/api/projects");
    if (!response.ok) throw new Error();
    render(await response.json());
    message.textContent = saved ? "Project saved as a draft." : "";
    save.disabled = false;
  } catch {
    message.textContent = (saved ? "Saved. " : "") + "Couldn’t refresh your projects.";
    retry.hidden = false;
  }
}

form.addEventListener("submit", async event => {
  event.preventDefault();
  if (save.disabled) return;
  const name = title.value.trim();
  if (!name) {
    message.textContent = "Enter a project name.";
    title.focus();
    return;
  }
  if (pending?.name !== name) pending = {name, key: crypto.randomUUID()};
  save.disabled = true;
  title.readOnly = true;
  message.textContent = "Saving…";
  try {
    const response = await fetch("/api/projects", {
      method: "POST",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify(pending)
    });
    if (response.status === 401) {
      message.textContent = "Allow cookies and reload your projects to save.";
      retry.hidden = false;
      return;
    }
    if (!response.ok) throw new Error();
    pending = undefined;
    title.value = "";
    await load(true);
  } catch {
    message.textContent = "Couldn’t confirm the save. Retry with the same name.";
    save.disabled = false;
  } finally {
    title.readOnly = false;
  }
});
retry.addEventListener("click", () => load());
load();
