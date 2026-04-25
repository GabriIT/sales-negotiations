/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        ink: '#101820',
        steel: '#1F3342',
        pine: '#0F5B4C',
        signal: '#D68A00',
        danger: '#B42318',
      },
    },
  },
  plugins: [],
};
