export const MANAGER_SCROLL_KEY = "managerScrollTo";

export function scrollToManagerSection(sectionId) {
  if (!sectionId) {
    window.scrollTo({ top: 0, behavior: "smooth" });
    return true;
  }
  const el = document.getElementById(sectionId);
  if (el) {
    el.scrollIntoView({ behavior: "smooth", block: "start" });
    return true;
  }
  return false;
}

export function queueManagerScroll(sectionId) {
  if (sectionId) {
    sessionStorage.setItem(MANAGER_SCROLL_KEY, sectionId);
  } else {
    sessionStorage.removeItem(MANAGER_SCROLL_KEY);
  }
}

export function consumeManagerScroll() {
  const id = sessionStorage.getItem(MANAGER_SCROLL_KEY);
  sessionStorage.removeItem(MANAGER_SCROLL_KEY);
  return id || "";
}
