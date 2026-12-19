CREATE TABLE
  users (
    id INT UNSIGNED PRIMARY KEY AUTO_INCREMENT                                ,
    username VARCHAR(100) NOT NULL                                            ,
    `password` VARCHAR(100) NOT NULL                                          ,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP                            ,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
  ) ENGINE=innodb;

INSERT INTO
  users (username, `password`)
VALUES
  ("joko", "joko123");