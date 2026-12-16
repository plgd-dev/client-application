const path = require('node:path')
const webpack = require('webpack');
const { CracoAliasPlugin } = require('react-app-alias-ex')

module.exports = {
  webpack: {
    alias: {
      '@': path.resolve(__dirname, 'src/'),
      '@shared-ui': path.resolve(__dirname, '../packages/shared-ui/src/'),
      '@shared-ui/*': path.resolve(__dirname, '../packages/shared-ui/src/*'),
    },
    plugins: {
      add: [
        new webpack.DefinePlugin({
          PRODUCTION: JSON.stringify(true),
          process: {},
          'process.env.NODE_ENV': JSON.stringify(process.env.NODE_ENV),
        })
      ]
    }
  },
  babel: {
    plugins: [
      ["@emotion/babel-plugin"],
      ["@babel/plugin-transform-react-jsx", {
        "runtime": "automatic",
        "importSource": "@emotion/react"
      }]
    ],
  },
  plugins: [
    {
      plugin: CracoAliasPlugin,
      options: {},
    },
  ],
}
