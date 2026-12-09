const user = requireUser();
const data = loadData();
const list = document.getElementById("requests");

function requestRow(request) {
  const date = new Date(request.created_at).toLocaleDateString();

  return `
    <div class="list-item row">
      <div>
        <h3>${escapeHtml(request.projectName)}</h3>
        <p class="muted">Project code: ${request.project_code}</p>
        <p class="muted">Sent ${date}</p>
      </div>
      <div>
        <span class="badge badge-pending">Pending approval</span>
        <button class="btn btn-small" onclick="cancelRequest(${request.id})">Cancel</button>
      </div>
    </div>
  `;
}

async function renderRequests() {
  try {
    const requests = await apiRequest("/join-requests/mine", {
      token: user.token,
    });

    renderLayout({ ...data, myRequests: requests }, user, "requests");

    list.innerHTML = requests.map(requestRow).join("") || 
      "<p class='list-item'>No pending requests.</p>";
  } catch (error) {
    list.textContent = error.message;
  }
}

async function cancelRequest(id) {
  try {
    await apiRequest(`/join-requests/${id}`, {
      method: "DELETE",
      token: user.token,
    });

    await renderRequests();
  } catch (error) {
    alert(error.message);
  }
}

renderRequests();
