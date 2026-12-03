import { createApp } from 'vue';
import App from './App.vue';
import { createAppRouter } from './router';
import './index.css';

createApp(App).use(createAppRouter()).mount('#app');
