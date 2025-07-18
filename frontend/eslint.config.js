import js from '@eslint/js'
import vue from 'eslint-plugin-vue'
import typescript from 'typescript-eslint'
import prettier from 'eslint-config-prettier'

export default [
  // Configuration de base JavaScript
  js.configs.recommended,

  // Configuration TypeScript
  ...typescript.configs.recommended,

  // Configuration Vue.js
  ...vue.configs['flat/essential'],

  // Configuration globale
  {
    files: ['**/*.{js,mjs,cjs,ts,vue}'],
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      parserOptions: {
        parser: typescript.parser,
        extraFileExtensions: ['.vue'],
      },
    },
    rules: {
      // Règles générales
      'no-console': process.env.NODE_ENV === 'production' ? 'warn' : 'off',
      'no-debugger': process.env.NODE_ENV === 'production' ? 'warn' : 'off',
      'no-unused-vars': 'off',

      // Règles TypeScript
      '@typescript-eslint/no-unused-vars': [
        'error',
        {
          argsIgnorePattern: '^_',
          varsIgnorePattern: '^_',
        },
      ],
      '@typescript-eslint/no-explicit-any': 'warn',

      // Règles Vue.js essentielles seulement
      'vue/multi-word-component-names': 'off',
    },
  },

  // Configuration Prettier (doit être en dernier)
  prettier,
]
