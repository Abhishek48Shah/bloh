package io.github.Abhishek48Shah.blog.exception;

import org.springframework.http.HttpStatusCode;

/**
 * AppExpection
 */
public class AppExpection extends RuntimeException {
    private final String errCode;
    private final HttpStatusCode httpStatusCode;

    protected AppExpection(HttpStatusCode statusCode, String errCode, String errMessage) {
        super(errMessage);
        this.errCode = errCode;
        this.httpStatusCode = statusCode;
    }

    protected HttpStatusCode getStatus() {
        return httpStatusCode;
    }

    protected String getErrCode() {
        return errCode;
    }

    protected String getErrMessage() {
        return super.getMessage();
    }
}
