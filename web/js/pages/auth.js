const signInForm = document.getElementById("signin-form");
const signUpForm = document.getElementById("signup-form");

signInForm.addEventListener("submit", async event => {
  event.preventDefault();
  clearErrors(signInForm);

  const email = document.getElementById("signin-email").value.trim();
  const password = document.getElementById("signin-password").value;

  try {
    const { access_token } = await apiRequest("/auth/login", {
      method: "POST",
      body: {email, password},
    });

    await openDashboard(access_token, email, email);
  } catch (error) {
    showError("signin-error", error.message);
  }

});

signUpForm.addEventListener("submit", async event => {
  event.preventDefault();
  clearErrors(signUpForm);

  const name = document.getElementById("signup-name").value.trim();
  const email = document.getElementById("signup-email").value.trim();
  const passwordInput = document.getElementById("signup-password");
  const password = passwordInput.value;

  try {
    const { access_token } = await apiRequest("/auth/register", {
      method: "POST",
      body: {name, email, password},
    });

    await openDashboard(access_token, name, email);

  } catch (error) {
    showError("signup-email-error", error.message);
  }

});

async function openDashboard(token, name, email) {
  setCurrentUser({ token, name, email });

  const profile = await apiRequest("/me", { token });
  setCurrentUser({ ...profile, token: getCurrentUser().token });
  window.location.href = "/dashboard.html";

}