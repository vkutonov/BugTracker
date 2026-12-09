
const user = requireUser();
const data = loadData();
const projectId = getParam("project");
let project;
let members;

const priorityFilter = document.getElementById("priority-filter");
const assigneeFilter = document.getElementById("assignee-filter");

function fillHeader() {
  document.title = `BugTrack · ${project.name}`;
  document.getElementById("breadcrumbs").textContent = `My Projects / ${project.name} / Kanban`;
  document.getElementById("project-name").textContent = project.name;
  document.getElementById("project-description").textContent = project.description;
  document.getElementById("create-link").href = `ticket-form.html?project=${project.id}`;
  
  const role = project.role;
  const settingsLink = document.getElementById("settings-link");
  settingsLink.href = `settings.html?project=${encodeURIComponent(project.id)}`;
  settingsLink.hidden = role !== "Owner";
  document.getElementById("create-link").hidden = role !== "Owner" && role !== "Tester";
  members.forEach(member => {assigneeFilter.add(new Option(member.name, member.user_id))
  });
}

function ticketCard(ticket) {
  const number = `BUG-${String(ticket.number).padStart(3, "0")}`;

  return `
    <a class="ticket-card" href="ticket.html?id=${encodeURIComponent(ticket.id)}">
      <span class="muted">${number}</span>
      <p>${escapeHtml(ticket.title)}</p>
      ${priorityBadge(ticket.priority)}
      <div class="muted" style="margin-top: 8px">
        ${escapeHtml(ticket.assignee?.name ?? "Unassigned")}
      </div>
    </a>
  `;
}

function column(status, tickets) {
  const cards = tickets.map(ticketCard).join("") || '<p class="muted">No tickets</p>';

  return `
    <div class="column column-${status.key}">
      <div class="column-head">
        <div class="row"><h3>${status.title}</h3><span class="muted">${tickets.length}</span></div>
        <span class="muted">${status.hint}</span>
      </div>
      ${cards}
    </div>
  `;
}

const apiStatusByColumn = {
  open: "Open",
  progress:"InProgress",
  review:"InReview",
  resolved:"Resolved"
};

let latestBoardRequest = 0;

async function renderBoard() {
  const request = ++latestBoardRequest;
  const board = document.getElementById("kanban");
  const count = document.getElementById("tickets-count");

  const filters = new URLSearchParams();
  if (priorityFilter.value) filters.set("priority", priorityFilter.value);
  if (assigneeFilter.value) filters.set("assignee", assigneeFilter.value);

  const query = filters.toString();
  const path = `/projects/${encodeURIComponent(project.id)}/tickets`;
  count.textContent = "Loading…";

  try {
    const tickets = await apiRequest(query ? `${path}?${query}` : path, {
      token: user.token
    });

    if (request !== latestBoardRequest) return;

    board.innerHTML = STATUSES.map(status =>
      column(status, tickets.filter(ticket => ticket.status === apiStatusByColumn[status.key]))
    ).join("");
    count.textContent = `${tickets.length} tickets`;
  } catch (error) {
    if (request !== latestBoardRequest) return;
    board.textContent = error.message;
    count.textContent = "";
  }
}

async function initKanban() {
  const board = document.getElementById("kanban");
  renderLayout(data, user, projectId);

  if (!projectId) {
    board.textContent = "Choose a project from My Projects.";
    return;
  }

  try {

    const path = `/projects/${encodeURIComponent(projectId)}`;
    const options = {token: user.token};

    [project, members] = await Promise.all([
      apiRequest(path, options),
      apiRequest(`${path}/members`, options)
    ]);

    fillHeader();
    priorityFilter.addEventListener("change", renderBoard);
    assigneeFilter.addEventListener("change", renderBoard);
    await renderBoard();
  } catch (error) {
    board.textContent = error.message;
  }
}

initKanban();
