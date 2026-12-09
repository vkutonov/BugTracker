const ticketActions = {
  take: { label: "Take into work", method: "POST", fields: ["deadline", "planning_basis"] },
  deadline: { label: "Change deadline", method: "PATCH", fields: ["deadline"] },
  "fix-results": { label: "Submit fix for review", method: "POST", fields: ["description", "release", "links"] },
  confirmation: { label: "Confirm fix", method: "POST", fields: ["comment"] },
  feedback: { label: "Return for rework", method: "POST", fields: ["text"] }
};

function parseTicketLink(value) {
  try {
    const url = new URL(value);
    if (url.hostname && ["http:", "https:"].includes(url.protocol)) return url;
  } catch {
    return null;
  }
  return null;
}

function readTicketActionBody(form, action) {
  const body = {};
  const limits = {
    planning_basis: { label: "Planning basis", max: 100 },
    description: { label: "Fix description", max: 1000 },
    release: { label: "Release", max: 100 },
    comment: { label: "Comment", max: 255 }
  };
  for (const field of action.fields) {
    const input = form.elements.namedItem(field);
    const value = input.value.trim();
    if (input.required && value === "") {
      throw new Error("Complete the required fields.");
    }

    const limit = limits[field];
    if (limit && Array.from(value).length > limit.max) {
      throw new Error(`${limit.label} must be at most ${limit.max} characters.`);
    }

    if (field === "deadline" && value < new Date().toISOString().slice(0, 10)) {
      throw new Error("Deadline cannot be in the past (UTC).");
    }

    if (field === "links") {
      const links = value.split(/\r?\n/).map(line => line.trim()).filter(Boolean);
      if (!links.length || links.some(link => !parseTicketLink(link))) {
        throw new Error("Enter at least one valid HTTP or HTTPS link, one per line.");
      }
      body.links = links;
    } else {
      body[field] = value;
    }
  }

  if (action.attempt?.id) body.fix_result_id = action.attempt.id;
  return body;
}

function renderTicketActions(ticket, project, currentUserId, ticketPath, options) {
  const actions = document.getElementById("ticket-actions");
  const dialog = document.getElementById("ticket-action-dialog");
  const form = document.getElementById("ticket-action-form");
  const title = document.getElementById("ticket-action-title");
  const message = document.getElementById("ticket-action-error");
  const cancel = document.getElementById("ticket-action-cancel");
  const submit = document.getElementById("ticket-action-submit");
  let selectedAction;

  function showError(text) {
    message.textContent = text;
    message.hidden = text === "";
  }

  function addAction(key, attempt) {
    const action = { ...ticketActions[key], path: `${ticketPath}/${key}`, attempt };
    const button = document.createElement("button");
    button.type = "button";
    button.className = "btn btn-primary";
    button.textContent = action.label;
    button.addEventListener("click", () => {
      selectedAction = action;
      form.reset();
      showError("");
      title.textContent = attempt ? `${action.label} · Attempt ${attempt.attempt}` : action.label;
      submit.textContent = action.label;

      for (const group of form.querySelectorAll("[data-action-field]")) {
        const field = group.dataset.actionField;
        const enabled = action.fields.includes(field);
        group.hidden = !enabled;
        form.elements.namedItem(field).disabled = !enabled;
      }
      if (action.fields.includes("deadline")) {
        const deadline = form.elements.namedItem("deadline");
        deadline.min = new Date().toISOString().slice(0, 10);
        if (key === "deadline" && ticket.deadline) {
          deadline.value = ticket.deadline.slice(0, 10);
        }
      }

      dialog.showModal();
    });
    actions.append(button);
  }

  const owner = project.role === "Owner";
  const isAssignee = Boolean(currentUserId) && ticket.assigned_id === currentUserId;
  const inProgress = ticket.status === "InProgress";
  const inReview = ticket.status === "InReview";

  if (ticket.status === "Open" && (owner || project.role === "Developer")) addAction("take");
  if ((inProgress || inReview) && (owner || isAssignee)) addAction("deadline");
  if (inProgress && isAssignee) addAction("fix-results");
  if (inReview && (owner || project.role === "Tester")) {
    const attempt = ticket.attempts?.at(-1);
    if (attempt?.id && !attempt.review) {
      addAction("confirmation", attempt);
      addAction("feedback", attempt);
    }
  }
  if (owner || currentUserId === ticket.author.id) {
    const edit = document.createElement("a");
    edit.className = "btn";
    edit.href = `ticket-form.html?id=${encodeURIComponent(ticket.id)}`;
    edit.textContent = "Edit ticket";
    actions.append(edit);
  }

  cancel.addEventListener("click", () => dialog.close());
  dialog.addEventListener("cancel", event => {
    if (submit.disabled) event.preventDefault();
  });
  form.addEventListener("submit", async event => {
    event.preventDefault();
    if (!selectedAction || submit.disabled) return;
    showError("");

    let body;
    try {
      body = readTicketActionBody(form, selectedAction);
    } catch (error) {
      showError(error.message);
      return;
    }

    submit.disabled = true;
    cancel.disabled = true;
    try {
      await apiRequest(selectedAction.path, { ...options, method: selectedAction.method, body });
      window.location.reload();
    } catch (error) {
      showError(error.message);
      submit.disabled = false;
      cancel.disabled = false;
    }
  });
}
