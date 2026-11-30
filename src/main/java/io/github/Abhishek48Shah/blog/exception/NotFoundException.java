package io.github.Abhishek48Shah.blog.exception;

import org.springframework.http.HttpStatus;

/**
 * NotFoundException
 */
public class NotFoundException extends AppExpection {
    public NotFoundException(String message) {
        super(HttpStatus.NOT_FOUND, "NOT_FOUND", (message == null || message.isBlank()) ? "The requested resource not found" : message);
    }
}
