package io.github.Abhishek48Shah.blog.exception;

import org.springframework.http.HttpStatus;

/**
 * ConflictException
 */
public class ConflictException extends AppExpection {
    public ConflictException(String message) {
        super(HttpStatus.CONFLICT, "CONFLICT", (message == null | message.isBlank()) ? "" : message);
    }

}
