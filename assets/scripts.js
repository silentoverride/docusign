import 'htmx.org'

import Alpine from 'alpinejs'

// Add Alpine instance to window object.
window.Alpine = Alpine

// Start Alpine.
Alpine.start()

function profilesApp() {
  return {
    profiles: [],
    init() {
      fetch('/api/profiles')
        .then(response => response.json())
        .then(data => {
          this.profiles = data;
        });
    },
    deleteProfile(profileId) {
      if (confirm('Are you sure you want to delete this profile?')) {
        fetch(`/api/profiles/${profileId}`, {
          method: 'DELETE',
        })
        .then(response => {
          if (response.ok) {
            this.profiles = this.profiles.filter(p => p.id !== profileId);
            // Or re-fetch the list
            // this.init(); 
          } else {
            alert('Failed to delete profile.');
          }
        });
      }
    },
  };
}

function formApp(data) {
  return {
    profiles: data.profiles,
    selectedProfileId: '',
    formData: {
      profile_name: '',
      full_name: '',
      residential_address: '',
      phone_number: '',
      // Add all other form fields here
    },
    loadProfile() {
      if (this.selectedProfileId) {
        fetch(`/api/profiles/${this.selectedProfileId}`)
          .then(response => response.json())
          .then(data => {
            this.formData = data;
          });
      } else {
        // Clear the form
        this.formData = {
          profile_name: '',
          full_name: '',
          residential_address: '',
          phone_number: '',
        };
      }
    },
    submitForm() {
      let url = '/api/profiles';
      let method = 'POST';

      if (this.selectedProfileId) {
        url = `/api/profiles/${this.selectedProfileId}`;
        method = 'PUT';
      }

      fetch(url, {
        method: method,
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(this.formData),
      })
      .then(response => response.json())
      .then(data => {
        alert('Profile saved!');
        // Optionally, redirect to the profiles page
        // window.location.href = '/profiles';
      })
      .catch(error => {
        console.error('Error:', error);
        alert('Failed to save profile.');
      });
    },
  };
}
