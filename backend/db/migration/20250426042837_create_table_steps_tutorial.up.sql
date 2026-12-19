CREATE TABLE
  steps (
    id INT UNSIGNED NOT NULL AUTO_INCREMENT                                   ,
    id_user INT UNSIGNED NOT NULL                                             ,
    `name` VARCHAR(100) NOT NULL                                              ,
    `status` BOOLEAN NOT NULL                                                 ,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP                            ,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id)                                                          ,
    FOREIGN KEY (id_user) REFERENCES users (id)
  );

CREATE TABLE
  tutorials (
    id INT UNSIGNED NOT NULL AUTO_INCREMENT                                   ,
    id_step INT UNSIGNED NOT NULL                                             ,
    `name` VARCHAR(100) NOT NULL                                              ,
    thumbnail VARCHAR(100) NOT NULL                                           ,
    video VARCHAR(100) NOT NULL                                               ,
    `description` TEXT NOT NULL                                               ,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP                            ,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id)                                                          ,
    FOREIGN KEY (id_step) REFERENCES steps (id)
  );