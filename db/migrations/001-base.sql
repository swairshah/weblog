-- Base schema
--
-- Migrations tracking table
CREATE TABLE IF NOT EXISTS migrations (
    migration_number INTEGER PRIMARY KEY,
    migration_name TEXT NOT NULL,
    executed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Posts table
CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    slug TEXT UNIQUE NOT NULL,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    published_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_posts_slug ON posts(slug);
CREATE INDEX IF NOT EXISTS idx_posts_published ON posts(published_at);

-- Sample post
INSERT OR IGNORE INTO posts (slug, title, content, summary, published_at) VALUES (
    'hello-world',
    'Hello, World',
    '## Welcome to the blog

This is the first post, written to test **code rendering**, *math rendering*, and general typography.

### Some Python

Here''s a function that computes the Fibonacci sequence using memoization:

```python
from functools import lru_cache

@lru_cache(maxsize=None)
def fib(n: int) -> int:
    """Return the nth Fibonacci number."""
    if n < 2:
        return n
    return fib(n - 1) + fib(n - 2)

# Print the first 20 Fibonacci numbers
for i in range(20):
    print(f"fib({i}) = {fib(i)}")
```

You can also use inline code like `numpy.array([1, 2, 3])` for quick references.

### Mathematics

Euler''s identity is often called the most beautiful equation in mathematics:

$$e^{i\pi} + 1 = 0$$

It connects five fundamental constants: $e$, $i$, $\pi$, $1$, and $0$.

The Gaussian integral is equally elegant:

$$\int_{-\infty}^{\infty} e^{-x^2} \, dx = \sqrt{\pi}$$

And the definition of the Riemann zeta function for $\text{Re}(s) > 1$:

$$\zeta(s) = \sum_{n=1}^{\infty} \frac{1}{n^s}$$

### What this blog supports

- Markdown rendering with full formatting
- Syntax-highlighted code blocks using Google Code Sans fonts
- LaTeX math via KaTeX (both inline $x^2$ and display mode)
- Dark theme inspired by terminal aesthetics
- Clean, monospace typography
',
    'A first post exploring code and math rendering.',
    '2025-01-15 12:00:00'
);

-- Record execution of this migration
INSERT OR IGNORE INTO migrations (migration_number, migration_name)
VALUES (001, '001-base');
