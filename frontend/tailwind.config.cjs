/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  corePlugins: { preflight: false },
  theme: { extend: { colors: { border: 'var(--line)', foreground: 'var(--ink)', primary: 'var(--primary)', muted: 'var(--grey)', card: '#fff' }, borderRadius: { lg: '10px', md: '8px' } } },
  plugins: [],
}
