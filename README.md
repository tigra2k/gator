# Gator is an RSS aggregator.
You will need PostgreSQL to run the application.

## INSTALL:
#### 1. Install PostgreSQL
#### 2. Install Go
#### 3. go install https://github.com/tigra2k/gator

###Create a file in your home directory called gatorconfig.json
###Write the structure in the file:
####  {"db_url":"postgres://username:password@127.0.0.1:5432/gator?sslmode=disable","current_user_name":""}

##Using:

#### User registration      - gator registration <username>
#### Login                  - gator login <username>
#### Show useres            - gator users
#### Add feed               - gator addfeed <name feed> <url>
#### Show feeds             - gator feeds
#### Follow feed            - gator follow <url>
#### Show following         - gator following
#### Unfollowing            - gator unfollowing <url>
#### Browse feeds           - gator browse <limit>
#### Run get feeds to DB    - gator agg <time(s,m,h)>

