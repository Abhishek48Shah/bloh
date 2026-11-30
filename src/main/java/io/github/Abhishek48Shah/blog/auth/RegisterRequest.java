package io.github.Abhishek48Shah.blog.auth;

import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

/**
 * RegisterRequest
 */

public record RegisterRequest(
        @NotBlank(message = "Username is required") @Size(max = 64, min = 3, message = "User name must be between 3 and 64 characters") String username,
        @NotBlank(message = "Email is required") @Email(message = "Must be a valid email") String email,
        @NotBlank(message = "Password is required") @Size(min = 8, max = 64, message = "Password must be between 8 to 64 characters") String password) {
    public RegisterRequest withHashedPassword(RegisterRequest request, String hashedPassword) {
        return new RegisterRequest(request.username, request.email, hashedPassword);
    }

}
