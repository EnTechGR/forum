// web/static/js/csrf.js

document.addEventListener('DOMContentLoaded', function() {
    // Get all forms that don't use GET method
    const forms = document.querySelectorAll('form:not([method="get"])');
    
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
    
    // Add CSRF token to all forms
    function updateFormsWithToken() {
        const token = getCSRFToken();
        if (!token) return;
        
        const csrfInputs = document.querySelectorAll('input[name="csrf_token"]');
        csrfInputs.forEach(function(input) {
            input.value = token;
        });
    }
    
    // Initial update of all forms
    updateFormsWithToken();
    
    // For any forms created dynamically after page load
    // Use a MutationObserver to detect new forms
    const observer = new MutationObserver(function(mutations) {
        let shouldUpdate = false;
        
        mutations.forEach(function(mutation) {
            if (mutation.addedNodes && mutation.addedNodes.length > 0) {
                // Check if any added nodes are forms or contain forms
                for (let i = 0; i < mutation.addedNodes.length; i++) {
                    const node = mutation.addedNodes[i];
                    if (node.nodeName === 'FORM' || 
                        (node.nodeType === 1 && node.querySelector('form'))) {
                        shouldUpdate = true;
                        break;
                    }
                }
            }
        });
        
        if (shouldUpdate) {
            updateFormsWithToken();
        }
    });
    
    // Start observing the document body for DOM changes
    observer.observe(document.body, { childList: true, subtree: true });
});