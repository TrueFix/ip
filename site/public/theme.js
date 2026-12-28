// Runs before the first paint, so a saved choice does not flash the other theme.
try {
  const theme = localStorage.getItem('theme')
  if (theme) document.documentElement.dataset.theme = theme
} catch {}
