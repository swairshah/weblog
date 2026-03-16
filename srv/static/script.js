// Theme toggle — matches vmux.sdan.io behavior
function toggleTheme() {
  var body = document.body;
  var html = document.documentElement;
  var btn = document.querySelector('.theme-toggle');
  if (html.getAttribute('data-theme') === 'light') {
    html.removeAttribute('data-theme');
    btn.textContent = '\u2600'; // ☀
    localStorage.setItem('theme', 'dark');
  } else {
    html.setAttribute('data-theme', 'light');
    btn.textContent = '\u263E'; // ☾
    localStorage.setItem('theme', 'light');
  }
}

// Apply saved theme on load
(function() {
  var saved = localStorage.getItem('theme');
  var btn = document.querySelector('.theme-toggle');
  if (btn) {
    if (saved === 'light') {
      btn.textContent = '\u263E'; // ☾
    } else {
      btn.textContent = '\u2600'; // ☀
    }
  }
})();
