CREATE TABLE
  tutorial_tambahans (
    id INT UNSIGNED AUTO_INCREMENT                                ,
    id_tutorial INT UNSIGNED NOT NULL                                         ,
    `name` VARCHAR(100) NOT NULL                                              ,
    link VARCHAR(100) NOT NULL                                                ,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP                            ,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id)                                                          ,
    FOREIGN KEY (id_tutorial) REFERENCES tutorials (id)
  );