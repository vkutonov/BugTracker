const user = requireUser();
const projectId = getParam("project");
const projectPath = `/projects/${projectId}`;
const options = { token: user.token };
let project;

async function loadSettings () {

  try {
    project = await apiRequest(projectPath, options);

    if (project.role !== "Owner") {
      window.location.href = `/kanban.html?project=${project.id}`;
      return;
    }

    project.members = await apiRequest(`${projectPath}/members`, options);
    project.requests = await apiRequest(`${projectPath}/join-requests`, options);
    render();
  } catch (error) {
    document.getElementById("breadcrumbs").textContent = error.message;
  }

}

function memberRow(member) {
  if (member.role === "Owner") {
    return `
      <div class="list-item row">
        <div><span class="avatar">${initials(member.name)}</span> ${escapeHtml(member.name)}</div>
        <span class="badge badge-role">Owner</span>
      </div>
    `;
  }

  const options = ["Developer", "Tester"]
    .map(role => `<option ${role === member.role ? "selected" : ""}>${role}</option>`)
    .join("");

  return `
    <div class="list-item row">
      <div><span class="avatar">${initials(member.name)}</span> ${escapeHtml(member.name)}</div>
      <div class="row">
        <select style="width: auto" onchange="changeRole('${member.id}', this.value)">${options}</select>
        <button class="btn btn-small btn-danger" onclick="removeMember('${member.id}')">Remove</button>
      </div>
    </div>
  `;
}

function requestRow(request) {
  const date = new Date(request.created_at).toLocaleDateString();

  return `
    <div class="list-item">
      <h3>${escapeHtml(request.applicant_name)}</h3>
      <p class="muted">Requested ${date}</p>
      <div class="row" style="justify-content: flex-start; margin-top: 8px">
        <button class="btn btn-small btn-danger"
                onclick="rejectRequest('${request.id}')">Reject</button>
        <select id="approve-role-${request.id}" aria-label="Роль участника">
          <option value="Developer">Developer</option>
          <option value="Tester">Tester</option>
        </select>
        <button class="btn btn-small btn-success"
                onclick="approveRequest('${request.id}')">Approve</button>
      </div>
    </div>
  `;
}

function render() {
  renderLayout(loadData(), user, project.id);

  document.getElementById("breadcrumbs").textContent = `My Projects / ${project.name} / Settings`;
  document.getElementById("back-link").href = `kanban.html?project=${project.id}`;
  document.getElementById("project-id").textContent = `Project ID: ${project.id}`;
  document.getElementById("name").value = project.name;
  document.getElementById("description").value = project.description;
  document.getElementById("invite-link").value = project.code;

  document.getElementById("members-title").textContent = `Participants · ${project.members.length} members`;
  document.getElementById("members").innerHTML = project.members.map(memberRow).join("");

  document.getElementById("requests-title").textContent = `Pending Requests · ${project.requests.length}`;
  document.getElementById("requests").innerHTML =
    project.requests.map(requestRow).join("") || `<p class="muted">No pending requests.</p>`;
}

async function updateSettings(path, method, body) {
  try {
    await apiRequest(path, { ...options, method, body });
    await loadSettings();
  } catch (error) {
    alert(error.message);
  }
}

function changeRole(id, role) {
  return updateSettings(`/members/${id}`, "PATCH", { role });
}

function removeMember(id) {
  return updateSettings(`/members/${id}`, "DELETE");
}

function approveRequest(id) {
  const role = document.getElementById(`approve-role-${id}`).value;
  return updateSettings(`/join-requests/${id}/approve`, "POST", {
    role
  });
}

function rejectRequest(id) {
  return updateSettings(`/join-requests/${id}/reject`, "POST");
}

document.getElementById("details-form").addEventListener("submit", event => {
  event.preventDefault();
  if (!project) return;

  const name = document.getElementById("name").value.trim();
  const description = document.getElementById("description").value.trim();

  if (!name) {
    showError("name-error", "Enter a project name.");
    return;
  }

  showError("name-error", "");
  updateSettings(projectPath, "PATCH", { name, description });
});

document.getElementById("copy-button").addEventListener("click", async event => {
  const button = event.currentTarget;
  const code = document.getElementById("invite-link").value;
  if (!code) return;

  try {
    await navigator.clipboard.writeText(code);
    button.textContent = "Copied!";
  } catch (error) {
    alert(error.message);
  }
});

document.getElementById("delete-button").addEventListener("click", () => {
  document.getElementById("delete-dialog").showModal();
});

document.getElementById("delete-confirm").addEventListener("click", async () => {
  if (!project) return;

  try {
    await apiRequest(projectPath, {...options, method: "DELETE" });
    window.location.href = "/dashboard.html";
  } catch (error) {
    alert(error.message)
  }
});

loadSettings();
