const user = requireUser();
const projectId = getParam("project");
const ticketId = getParam("id");
const form = document.getElementById("ticket-form");
const submitButton = form.querySelector('button[type="submit"]');
const limits = { title: 200, description: 5000, steps: 5000 };

async function initTicketForm() {
  renderLayout(loadData(), user, projectId);

  if (!projectId && !ticketId) {
    showError("form-load-error", "Open a project’s Kanban to create a ticket.");
    return;
  }

  const options = { token: user.token };
  const ticketPath = ticketId ? `/tickets/${encodeURIComponent(ticketId)}` : null;
  let projectPath;

  try {
    const ticket = ticketPath ? await apiRequest(ticketPath, options) : null;
    const activeProjectId = ticket?.project_id ?? projectId;
    projectPath = `/projects/${encodeURIComponent(activeProjectId)}`;
    const project = await apiRequest(projectPath, options);
    document.getElementById("form-project").textContent = `Project: ${project.name}`;
    document.getElementById("breadcrumbs").textContent =
      `My Projects / ${project.name} / ${ticket ? "Edit ticket" : "New ticket"}`;
    document.getElementById("cancel-link").href = ticket
      ? `ticket.html?id=${encodeURIComponent(ticket.id)}`
      : `kanban.html?project=${encodeURIComponent(project.id)}`;

    if (ticket) {
      if (project.role !== "Owner") {
        const currentUserId = user.id ?? (await apiRequest("/me", options)).id;
        if (currentUserId !== ticket.author.id) {
          showError("form-load-error", "Only the author or project owner can edit this ticket.");
          return;
        }
      }

      document.title = "BugTrack · Edit Ticket";
      document.getElementById("form-title").textContent = "Edit Ticket";
      document.getElementById("create-ticket-hint").hidden = true;
      submitButton.textContent = "Save Changes";
      for (const field of [...Object.keys(limits), "priority"]) {
        document.getElementById(field).value = ticket[field];
      }
    } else if (!["Owner", "Tester"].includes(project.role)) {
      showError("form-load-error", "Only project owners and testers can create tickets.");
      return;
    }
  } catch (error) {
    showError("form-load-error", error.message);
    return;
  }

  form.hidden = false;
  form.addEventListener("submit", async event => {
    event.preventDefault();
    if (submitButton.disabled) return;
    clearErrors(form);

    const body = { priority: document.getElementById("priority").value };
    let valid = true;

    for (const [field, limit] of Object.entries(limits)) {
      const value = document.getElementById(field).value.trim();
      body[field] = value;

      if (!value || Array.from(value).length > limit) {
        showError(`${field}-error`, value ? `Use at most ${limit} characters.` : "This field is required.");
        valid = false;
      }
    }

    if (!valid) return;
    submitButton.disabled = true;

    try {
      const ticket = await apiRequest(ticketPath ?? `${projectPath}/tickets`, {
        method: ticketPath ? "PATCH" : "POST",
        body,
        token: user.token
      });
      window.location.href = `ticket.html?id=${encodeURIComponent(ticket.id)}`;
    } catch (error) {
      showError("ticket-submit-error", error.message);
      submitButton.disabled = false;
    }
  });
}

initTicketForm();
