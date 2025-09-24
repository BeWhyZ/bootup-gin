!/bin/bash

set -e

echo 'change resource.json start'

echo '****************************************'
echo 'CI_JOB_URL        = ' $CI_JOB_URL
echo 'GITLAB_USER_EMAIL = ' $GITLAB_USER_EMAIL
echo 'CI_COMMIT_TITLE   = ' $CI_COMMIT_TITLE
echo 'ENV               = ' $ENV
echo 'IMAGE_CRON        = ' $IMAGE
echo '****************************************'

sed -i "s#<refer>#${CI_JOB_URL}#g" ./resource.json
sed -i "s#<author>#${GITLAB_USER_EMAIL}#g" ./resource.json
sed -i "s#<message>#${CI_COMMIT_TITLE}#g" ./resource.json
sed -i "s#<env>#${ENV}#g" ./resource.json
sed -i "s#<image>#${IMAGE}#g" ./resource.json

echo 'change resource.json end'
cat ./resource.json

http_code=$(curl -X POST -H "Content-Type:application/json" \
            --data-binary @./resource.json \
            -s -o rsp.json \
            -w '%{http_code}' \
            https://webhook.example.com/images/update)

echo 'HTTP Response' $http_code
cat rsp.json

if [[ $http_code -eq 200 ]]; then
    exit 0
fi
exit 1