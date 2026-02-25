FROM node:alpine

WORKDIR /opt/linter

# - eslint@8: Used for JS linting (v8 is easier for zero-config setups)
# - eslint-plugin-html: Allows ESLint to "see" JS inside <script> tags
# - htmlhint: Used for HTML structure linting
RUN npm install --no-package-lock --no-save \
    eslint@8 \
    eslint-plugin-html \
    htmlhint

# create a minimal default config for ESLint. 
RUN echo '{"plugins":["html"],"extends":"eslint:recommended","env":{"browser":true,"es2021":true}}' > .eslintrc.json

ENV PATH="/opt/linter/node_modules/.bin:$PATH"