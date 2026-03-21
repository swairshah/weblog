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

// Auto-resize demo iframes to fit content (no scrollbars)
function resizeIframe(iframe) {
  try {
    var h = iframe.contentWindow.document.documentElement.scrollHeight;
    if (h > 50) iframe.style.height = h + 'px';
  } catch(e) {}
}

// Toggle demo collapse
function toggleDemo(btn) {
  var wrap = btn.closest('.demo-wrap');
  if (wrap) wrap.classList.toggle('collapsed');
}

// On page load, resize all demo iframes
document.addEventListener('DOMContentLoaded', function() {
  var frames = document.querySelectorAll('.demo-frame');
  frames.forEach(function(f) {
    f.addEventListener('load', function() { resizeIframe(f); });
    // Also try after a delay for slow-rendering content
    setTimeout(function() { resizeIframe(f); }, 1500);
    setTimeout(function() { resizeIframe(f); }, 3000);
  });
});
