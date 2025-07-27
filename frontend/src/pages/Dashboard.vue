<template>
  <div class="p-4 space-y-4">
    <div class="bg-white border-l-4 border-blue-500 shadow p-4 rounded-md">
      <h2 class="text-lg font-semibold text-gray-800 mb-1">
        Bienvenue dans Animator
      </h2>

      <p class="text-gray-700">
        Ce logiciel vous permet de <strong>créer</strong>,
        <strong>importer</strong> et <strong>enregistrer</strong> des animations
        personnalisées.
      </p>

      <p class="text-gray-700 mt-2">
        Une fois finalisées, elles peuvent être transmises à
        <span class="font-semibold text-blue-600">Luminax Router</span>, un
        autre outil dédié, afin d'être diffusées en temps réel sur une
        installation LED.
      </p>

      <p class="text-gray-700 mt-4">
        Les animations peuvent être <strong>importées</strong> au format
        <code class="bg-gray-100 text-sm px-1 rounded">.json</code>, généré par
        Animator ou compatible avec le protocole Luminax.
      </p>

      <div class="bg-gray-50 border border-gray-200 rounded-md mt-4 p-4">
        <p class="text-sm font-medium text-gray-800 mb-2">
          Étapes d'utilisation :
        </p>
        <ul class="space-y-2">
          <li class="flex items-start gap-2 text-gray-700">
            <span class="text-green-500">✓</span>
            <span>Créer une nouvelle animation</span>
          </li>
          <li class="flex items-start gap-2 text-gray-700">
            <span class="text-green-500">✓</span>
            <span>Ajouter des entités et des couleurs</span>
          </li>
          <li class="flex items-start gap-2 text-gray-700">
            <span class="text-green-500">✓</span>
            <span>Prévisualiser votre animation</span>
          </li>
          <li class="flex items-start gap-2 text-gray-700">
            <span class="text-green-500">✓</span>
            <span
              >Enregistrer et exporter au format
              <code class="bg-gray-100 text-sm px-1 rounded">.json</code></span
            >
          </li>
          <li class="flex items-start gap-2 text-gray-700">
            <span class="text-green-500">✓</span>
            <span
              >Envoyer vers
              <span class="font-semibold text-blue-600"
                >Luminax Router</span
              ></span
            >
          </li>
        </ul>
      </div>

      <p class="text-gray-700 mt-4">
        Pour plus d’informations, consultez la
        <a href="#" class="text-blue-600 underline">documentation officielle</a
        >.
      </p>
    </div>
  </div>
</template>
