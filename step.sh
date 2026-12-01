#!/bin/bash
set -ex

echo "This is the value specified for the input 'example_step_input': ${example_step_input}"

#
# --- Export Environment Variables for other Steps:
# You can export Environment Variables for other Steps with
#  envman, which is automatically installed by `bitrise setup`.
# A very simple example:
envman add --key EXAMPLE_STEP_OUTPUT --value 'the value you want to share'
# Envman can handle piped inputs, which is useful if the text you want to
# share is complex and you don't want to deal with proper bash escaping:
#  cat file_with_complex_input | envman add --KEY EXAMPLE_STEP_OUTPUT
# You can find more usage examples on envman's GitHub page
#  at: https://github.com/bitrise-io/envman

#
# --- Exit codes:
# The exit code of your Step is very important. If you return
#  with a 0 exit code `bitrise` will register your Step as "successful".
# Any non zero exit code will be registered as "failed" by `bitrise`.

# Do not trace credential assignments; xtrace would print the PAT in the build log.
set +x
export JIRA_BASE_URL="${jira_base_url}"
export JIRA_API_TOKEN="${jira_api_token}"

KERNEL_NAME=$(uname | awk '{print tolower($0)}')
PACKAGE_DIRNAME=gojira-${KERNEL_NAME}-amd64
STEP_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PACKAGE_PATH="${STEP_DIR}/gojira/dist/${PACKAGE_DIRNAME}.zip"
PACKAGE_TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${PACKAGE_TMP_DIR}"' EXIT

unzip -o "${PACKAGE_PATH}" -d "${PACKAGE_TMP_DIR}"

# Install gojira to system
cp "${PACKAGE_TMP_DIR}/gojira" /usr/local/bin/gojira
if [ ! -e "${PWD}/gojira" ]; then
  cp "${PACKAGE_TMP_DIR}/gojira" "${PWD}/gojira"
fi

# Gojira localtion
# - curretdir/gojira
# - /usr/local/bin/gojira
# You can access gojira 
# ./gojira or gojira(system-wide)

echo "${content}" | bash
