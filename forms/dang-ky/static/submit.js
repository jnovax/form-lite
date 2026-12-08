for (const form of document.querySelectorAll("form[data-submit-once]")) {
  const button = form.querySelector('button[type="submit"]');
  const label = button.querySelector("[data-submit-label]");
  const progress = button.querySelector("[data-submit-progress]");

  function setSubmitting(active) {
    button.disabled = active;
    form.setAttribute("aria-busy", String(active));
    label.hidden = active;
    progress.hidden = !active;
  }

  form.addEventListener("submit", (event) => {
    if (form.getAttribute("aria-busy") === "true") {
      event.preventDefault();
      return;
    }
    if (!event.defaultPrevented) setSubmitting(true);
  });

  // Browsers can restore the previous button state when navigating back.
  window.addEventListener("pageshow", () => setSubmitting(false));
}
