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

// Toggle demo collapse
function toggleDemo(btn) {
  var wrap = btn.closest('.demo-wrap');
  if (wrap) wrap.classList.toggle('collapsed');
}

// Listen for postMessage from demo iframes to auto-resize
window.addEventListener('message', function(e) {
  if (e.data && e.data.type === 'demo-resize' && e.data.height) {
    var iframes = document.querySelectorAll('.demo-frame');
    for (var i = 0; i < iframes.length; i++) {
      try {
        if (iframes[i].contentWindow === e.source) {
          iframes[i].style.height = e.data.height + 'px';
          break;
        }
      } catch(err) {}
    }
  }
});
