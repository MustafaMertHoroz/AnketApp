#!/bin/bash

# Find all Go files and replace social-media-app with anketapp
find . -name "*.go" -type f -exec sed -i 's/social-media-app\/internal/anketapp\/internal/g' {} \;
find . -name "*.go" -type f -exec sed -i 's/social-media-app\/docs/anketapp\/docs/g' {} \;

echo "Import paths fixed!"