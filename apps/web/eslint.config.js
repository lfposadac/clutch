import js from '@eslint/js'
import globals from 'globals'
import reactHooks from 'eslint-plugin-react-hooks'
import tseslint from 'typescript-eslint'

export default tseslint.config(
  { ignores: ['dist', 'src/api/schema.d.ts', 'src/demo/wasm'] },
  {
    extends: [js.configs.recommended, ...tseslint.configs.recommended],
    files: ['**/*.{ts,tsx}'],
    languageOptions: { ecmaVersion: 2022, globals: globals.browser },
    plugins: { 'react-hooks': reactHooks },
    rules: {
      ...reactHooks.configs.recommended.rules,
      // Toda petición pasa por src/api/client.ts (sesión y renovación).
      'no-restricted-globals': ['error', { name: 'fetch', message: 'Usa api de src/api/client.ts' }],
      'no-restricted-syntax': ['error', { selector: "MemberExpression[object.name='localStorage']", message: 'Nada de localStorage: ver docs/web.md' }],
    },
  },
  {
    files: ['src/api/client.ts', 'src/**/*.test.ts'],
    rules: { 'no-restricted-globals': 'off' },
  },
)
