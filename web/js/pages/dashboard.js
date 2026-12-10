
const user = requireUser();
const data = loadData();

renderLayout(data, user, "dashboard", { projects: [] });
document.getElementById("welcome").textContent =
  `Welcome back, ${user.name.split(" ")[0]}. Here are the projects you are working on.`;

function countOpenTickets(projectId) {
  return data.tickets.filter(t => t.projectId === projectId && t.status !== "resolved").length;
}

function projectCard(project) {
  return `
    <div class="card project-card">
      <h3>
        ${escapeHtml(project.name)}
        <span class="badge badge-role">${escapeHtml(project.role)}</span>
      </h3>
      <p class="muted">${escapeHtml(project.description)}</p>
      <p class="muted meta">
        Project code: ${escapeHtml(project.code)}
      </p>
      <div class="footer">
        <span class="muted">Project ID: ${project.id}</span>
        <a href="kanban.html?project=${project.id}">Open Project →</a>
      </div>
    </div>
  `;
}

async function renderProjects() {

  const list = document.getElementById("projects")
  try {
    const projects = await apiRequest("/projects", { token: user.token });
    renderLayout(data, user, "dashboard", { projects });
      
    list.innerHTML = projects.map(projectCard).join("");
    document.getElementById("projects-count").textContent = `${projects.length} projects`;

  } catch (error) {
    list.textContent = error.message;
  }
  
}

function makeProjectId(name) {
  const letters = initials(name).slice(0, 2).padEnd(2, "X");
  const number = String(data.projects.length + 1).padStart(3, "0");
  return `${letters}-${number}`;
}

const createDialog = document.getElementById("create-dialog");
const createForm = document.getElementById("create-form");

document.getElementById("create-open").addEventListener("click", () => {
  createForm.reset();
  clearErrors(createForm);
  createDialog.showModal();
});

createForm.addEventListener("submit", async event => {
  event.preventDefault();
  clearErrors(createForm);

  const code = document.getElementById("project-code").value.trim();
  const name = document.getElementById("project-name").value.trim();
  const description = document.getElementById("project-description").value.trim();

  try {
    await apiRequest("/projects", {
      method: "POST",
      token: user.token,
      body: { code, name, description },
    });
    
    createDialog.close();
    await renderProjects();
  } catch (error) {
    showError("project-name-error", error.message);
  }

});

const joinDialog = document.getElementById("join-dialog");
const joinForm = document.getElementById("join-form");

document.getElementById("join-open").addEventListener("click", () => {
  joinForm.reset();
  clearErrors(joinForm);
  joinDialog.showModal();
});

joinForm.addEventListener("submit", async event => {
  event.preventDefault();
  clearErrors(joinForm);

  const code = document.getElementById("join-id").value.trim().toUpperCase();

  try {
    await apiRequest("/join-requests", {
      method: "POST",
      token: user.token,
      body: { code },
    });

    window.location.href = "/requests.html";
  } catch (error) {
    showError("join-error", error.message)
  }
});

renderProjects();
