# Argon2 Parameter Tuning

This document outlines the decision and justification for updating the Argon2 parameters used for password hashing in this application.

## Previous Parameters

The previous Argon2 parameters were:

- **memory**: 64 * 1024 (64MB)
- **iterations**: 3
- **parallelism**: 2

## New Recommended Parameters

The new parameters have been updated to:

- **memory**: 128 * 1024 (128MB)
- **iterations**: 4
- **parallelism**: 2

## Justification for Changes

The updated parameters provide a stronger security posture against modern hardware-based attacks, particularly those using GPUs.

1.  **Increased Memory (from 64MB to 128MB)**: The memory parameter is a critical factor in defending against GPU-based cracking attacks. By increasing the memory cost, we make it significantly more difficult and expensive for an attacker to perform large-scale parallel attacks.

2.  **Increased Iterations (from 3 to 4)**: The iterations parameter increases the computational cost of the hash, making brute-force attacks slower. This change adds an extra layer of security without a noticeable impact on user experience during login or registration.

3.  **Parallelism (remains 2)**: The parallelism parameter is kept at 2, which is a safe and common value for most web server environments. It balances performance and resource utilization effectively.

These changes represent a proactive measure to enhance the security of user passwords in line with current best practices.