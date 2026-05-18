/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,jsx}'],
  theme: {
    extend: {
      colors: {
        bg: '#050505',
        surface: '#111111',
        border: '#2a2a2a',
        primary: '#ef4444',
        success: '#ef4444',
        accent: '#ef4444'
      }
    }
  },
  plugins: []
}
