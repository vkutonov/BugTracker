
async function apiRequest(path, {method = "GET", body, token} = {}) {
    const headers = {};
    if (body !== undefined) headers["Content-Type"] = "application/json";
    if (token) headers.Authorization = `Bearer ${token}`;

    const response = await fetch(`/api/v1${path}`, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
    });

    const data = await response.json().catch(() => null);

    if (!response.ok) {
        if (response.status == 401 && token) logout();
        throw new Error(data?.error || data?.errors || `HTTP ${response.status}`);
    }

    return data;
    
}