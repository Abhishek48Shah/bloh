package io.github.Abhishek48Shah.blog.exception;

import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

/**
 * GlobalException
 */
@RestControllerAdvice
public class GlobalException {
    public record ErrorResponse(String errCode, String errMessage) {
    }

    @ExceptionHandler(NotFoundException.class)
    public ResponseEntity<ErrorResponse> handleNotFound(NotFoundException ex) {
        return ResponseEntity.status(ex.getStatus()).body(new ErrorResponse(ex.getErrCode(), ex.getErrMessage()));
    }

    @ExceptionHandler(BadRequestException.class)
    public ResponseEntity<ErrorResponse> handleBadRequest(BadRequestException ex) {
        return ResponseEntity.status(ex.getStatus()).body(new ErrorResponse(ex.getErrCode(), ex.getErrMessage()));
    }

}
