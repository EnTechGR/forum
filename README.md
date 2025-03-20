## Notes: 

### For the database:

- Updated diagram and schema.sql to the current schema

- Added reactions_id to reactions table fo consistency and so that either post_id or comment_id can be null 

- Added category_id also to the bd and indexed so every category can be faster to trace

- Added constraints in username in user table
``` sql
CHECK (length(username) >= 3 AND length(username) <= 15) -- minimum length 3 and maximum length 15
CHECK (username GLOB '[a-zA-Z0-9_]*') --  ensures username has at least one alphanumeric or underscore character
CHECK (username NOT GLOB '*[^a-zA-Z0-9_]*'), -- ensures username doesn't contain any characters outside our allowed set
```

- Added constraint in hashed_password in user_auth table
``` sql
password_hash TEXT NOT NULL 
    CHECK (length(password_hash) = 60), -- bcrypt always provides a 60 character hash so we should expect this specific length
``` 

### Considerations

- consider moving AuthService to its own directory so we can add it to middleware instead of user-session repo