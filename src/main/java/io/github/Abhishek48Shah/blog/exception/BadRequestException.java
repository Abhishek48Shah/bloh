package io.github.Abhishek48Shah.blog.exception;

import org.springframework.http.HttpStatus;

/**
 * BadRequestException
 */
public class BadRequestException extends AppExpection {
    public BadRequestException(String message) {
        super(HttpStatus.BAD_REQUEST, "BAD_REQUEST", message);
    }
}
