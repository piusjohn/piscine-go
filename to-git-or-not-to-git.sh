curl -s https://acad.learn2earn.org.ng/assets/superhero/all.json | jq -r '.[] | select(.id == 170) | "name: \(.name)\npower: \(.powerstats.power)\ngender: \(.appearance.gender)"'
