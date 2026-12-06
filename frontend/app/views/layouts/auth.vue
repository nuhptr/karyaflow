<template>
   <div class="auth-layout">
      <div class="auth-layout-content">
         <div class="auth-brand-block">
            <img src="/logo.svg" alt="Karyaflow" class="auth-brand-mark" />
            <h1 class="auth-brand-title">Karyaflow</h1>
            <p class="auth-brand-description">Modern Human Resource Information System</p>
         </div>
         <div class="auth-panel">
            <slot />
         </div>
      </div>
   </div>
</template>
