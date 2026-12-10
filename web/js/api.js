let refresh = null;

async function readApiResponse(response) {
    if (response.status === 204) return null;

    const data = await response.json().catch(() => null);

    if (!response.ok) {
        throw new Error(data?.error || data?.errors || `HTTP ${response.status}`);
    }
    if (data === null) {
        throw new Error(`Expected JSON (HTTP ${response.status})`);
    }

    return data;
}


function refreshAccessToken() {
    if (!refresh) {
        refresh = (async () => {
            const response = await fetch("/api/v1/auth/refresh", { method: "POST" });

            if (response.status === 401) endLocalSession();

            const { access_token } = await readApiResponse(response);
            const current = getCurrentUser();

            if (!current || !access_token) {
                throw new Error("Could not refresh session.");
            }

            setCurrentUser({ ...current, token: access_token });
            return access_token;
        })().finally(() => {
            refresh = null;
        });
    }

    return refresh;
}


async function apiRequest(path, {method = "GET", body, token} = {}) {
    async function send(access) {
        const headers = {};
        if (body !== undefined) headers["Content-Type"] = "application/json";
        if (access) headers.Authorization = `Bearer ${access}`;

        return fetch(`/api/v1${path}`, {
            method,
            headers,
            body: body === undefined ? undefined : JSON.stringify(body),
        });
    }

    const access = token && (getCurrentUser()?.token || token);
    let response = await send(access);

    if (response.status === 401 && access) {
    const latest = getCurrentUser()?.token;
    if (!latest) return readApiResponse(response);

    const next = latest !== access ? latest : await refreshAccessToken();
    response = await send(next);
  }

  return readApiResponse(response);
    
}