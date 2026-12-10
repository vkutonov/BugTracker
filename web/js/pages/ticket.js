const user = requireUser();
const ticketId = getParam("id");

const statusTitles = {
  Open: "Open",
  InProgress: "In Progress",
  InReview: "In Review",
  Resolved: "Resolved"
};

function setText(id, text) {
  document.getElementById(id).textContent = text;
}

function formatDate(value) {
  if (!value) return "—";

  return new Intl.DateTimeFormat("en-GB", {
    dateStyle: "medium",
    timeZone: "UTC"
  }).format(new Date(value));
}

function appendText(parent, tag, text) {
  const element = document.createElement(tag);
  element.textContent = text;
  parent.append(element);
  return element;
}

function renderHistory(attempts) {
  const container = document.getElementById("ticket-attempts");
  container.replaceChildren();

  if (attempts.length === 0) {
    appendText(container, "p", "No fixes submitted yet.");
    return;
  }

  for (const attempt of attempts) {
    const section = document.createElement("section");
    appendText(section, "h3", `Attempt ${attempt.attempt} · ${attempt.release}`);
    appendText(section, "p", `${attempt.author.name} · ${formatDate(attempt.submitted_at)}`);
    appendText(section, "p", attempt.description);

    const links = document.createElement("ul");
    for (const rawLink of attempt.links) {
      const url = parseTicketLink(rawLink);
      if (!url) continue;

      const item = document.createElement("li");
      const link = appendText(item, "a", rawLink);
      link.href = url.href;
      links.append(item);
    }
    section.append(links);

    if (attempt.review) {
      const review = attempt.review;
      const label = review.kind === "confirmation" ? "Confirmed" : "Returned for rework";
      appendText(section, "p", `${label} · ${review.author_name} · ${formatDate(review.created_at)}`);
      if (review.text) appendText(section, "p", review.text);
    } else {
      appendText(section, "p", "Waiting for review");
    }

    container.append(section);
  }
}

async function initTicket() {
  renderLayout(loadData(), user);
  const backLink = document.getElementById("back-link");
  backLink.href = "dashboard.html";
  backLink.textContent = "My Projects";

  if (!ticketId) {
    setText("ticket-message", "Ticket ID is missing.");
    return;
  }

  setText("ticket-message", "Loading ticket…");

  try {
    const options = { token: user.token };
    const ticketPath = `/tickets/${encodeURIComponent(ticketId)}`;
    const ticket = await apiRequest(ticketPath, options);
    const project = await apiRequest(`/projects/${encodeURIComponent(ticket.project_id)}`, options);
    const number = `BUG-${String(ticket.number).padStart(3, "0")}`;

    document.title = `BugTrack · ${number}`;
    setText("breadcrumbs", `My Projects / ${project.name} / ${number}`);
    setText("ticket-title", ticket.title);
    setText("ticket-meta", `${number} · Created ${formatDate(ticket.created_at)} by ${ticket.author.name}`);
    setText("ticket-description", ticket.description);
    setText("ticket-status", statusTitles[ticket.status] ?? ticket.status);
    setText("ticket-author", ticket.author.name);
    setText("ticket-assignee", ticket.assignee?.name ?? "Unassigned");
    setText("ticket-created", formatDate(ticket.created_at));
    setText("ticket-deadline", formatDate(ticket.deadline));
    setText("ticket-planning-basis", ticket.planning_basis ?? "—");
    document.getElementById("ticket-priority").innerHTML = priorityBadge(ticket.priority);

    const steps = document.getElementById("ticket-steps");
    for (const step of ticket.steps.split("\n")) {
      if (step.trim()) appendText(steps, "li", step);
    }

    renderHistory(ticket.attempts ?? []);
    backLink.href = `kanban.html?project=${encodeURIComponent(project.id)}`;
    backLink.textContent = "Back to Kanban";
    document.getElementById("ticket-content").hidden = false;
    setText("ticket-message", "");
    const profile = user.id ? user : await apiRequest("/me", options).catch(() => null);
    renderTicketActions(ticket, project, profile?.id, ticketPath, options);
  } catch (error) {
    setText("ticket-message", error.message);
  }
}

initTicket();
