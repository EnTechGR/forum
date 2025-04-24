// web/static/js/csrf.js

document.addEventListener('DOMContentLoaded', function() {
    // Function to get CSRF token from cookies
    function getCSRFToken() {
        const name = 'csrf_token=';
        const decodedCookie = decodeURIComponent(document.cookie);
        const cookieArray = decodedCookie.split(';');
        
        for (let i = 0; i < cookieArray.length; i++) {
            let cookie = cookieArray[i].trim();
            if (cookie.indexOf(name) === 0) {
                return cookie.substring(name.length, cookie.length);
            }
        }
        return '';
    }
    
    // Get all forms that don't use GET method
    const forms = document.querySelectorAll('form:not([method="get"])');
    
    // Add CSRF token to all forms if it's not already present
    forms.forEach(function(form) {
        let hasToken = false;
        const inputs = form.querySelectorAll('input');
        
        inputs.forEach(function(input) {
            if (input.name === 'csrf_token') {
                hasToken = true;
                // Update token value in case it's stale
                input.value = getCSRFToken();
            }
        });
        
        // If no token input exists, add one
        if (!hasToken) {
            const tokenInput = document.createElement('input');
            tokenInput.type = 'hidden';
            tokenInput.name = 'csrf_token';
            tokenInput.value = getCSRFToken();
            form.appendChild(tokenInput);
        }
    });
    
    // Add CSRF token to AJAX requests
    const originalFetch = window.fetch;
    window.fetch = function(url, options) {
        options = options || {};
        options.headers = options.headers || {};
        
        // Only add token for non-GET requests
        if (options.method && options.method !== 'GET') {
            options.headers['X-CSRF-Token'] = getCSRFToken();
        }
        
        return originalFetch(url, options);
    };
});