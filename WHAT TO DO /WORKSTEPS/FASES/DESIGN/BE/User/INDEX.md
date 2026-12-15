# USER SERVICE
## CREATE USER
**ONLY FOR ADMIN**\

###all models follow this same trick to reach the database
![all models follow the same trick](../model.png)

**controller takes the request and get data**\
**after getting the data it returns the answer of model method**\
**it verifies data create the object and returns response of the repository**\
**repository uses the data to communicate with the database and returns data of database after verifing my pattern stops at the end where it stops and turn around and evrey wrong answer throws an error and each return is wrapped in a try catch that catches the error and decide what code to return**
###demonstration test using sequence diagram
![seauence](../sequence.png)


## LOGIN
**takes name and password and logs user in**\

## GET USER INFORMATION

## GET ALL USERS INFORMATION
