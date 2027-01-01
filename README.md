# Relais

Client Git en français pour travailler sur deux ordinateurs Windows sans ligne de commande. Il montre quels projets sont à jour, à envoyer ou à récupérer.

![Liste des projets avec leur état](docs/capture.png)

- Envoi et récupération en un clic, sans envoi forcé
- Historique des versions et retour à une version précédente
- Application Windows en un seul fichier, avec Git inclus

Technologies : Go pour l'application et les commandes Git, React et TypeScript pour l'interface.

Réalisé avec l'aide d'outils d'IA.

Lire [le guide de démarrage](DEMARRAGE.txt) avant d’importer des fichiers.
Les exemples sont quatre vrais dépôts Git locaux, reliés à des dépôts de test sur le même disque.

## Architecture

- Interface React, TypeScript, Inter et Lucide, compilée avec esbuild et embarquée dans l’exécutable Go.
- Fenêtre Edge en mode application avec navigateur système en secours. Le serveur HTTP écoute uniquement sur une adresse de bouclage et un port aléatoire. Les actions requièrent l’origine de la fenêtre et un jeton éphémère.
- Git installé sur le PC, via des arguments séparés. L’authentification HTTPS passe par les outils de Git. Les projets, favoris et le nom du poste sont enregistrés dans le fichier local projets.json.
- Un dépôt par projet. La branche active est utilisée sur chaque poste. La récupération accepte uniquement une avance directe. Les envois forcés ne sont pas proposés. La restauration crée un nouveau commit qui reprend l’arbre de la version choisie.
- Les synchronisations vérifient le dépôt. Le contrôle automatique au démarrage télécharge les références sans appliquer les changements. Le suivi courant relit le disque toutes les 30 secondes lorsque le tableau de bord est visible. Utiliser Actualiser pour une nouvelle vérification du serveur.

## Construction

Prérequis de développement : Git récent, Node.js 22 ou 24 avec npm, Go 1.24 ou ultérieur. La compilation de développement demande Git sur la machine cible. La version autonome Windows inclut MinGit et nécessite un navigateur récent.

Depuis la racine du projet, exécuter dans PowerShell sur Windows x64

~~~powershell
npm ci
npm run build
go test ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o Relais.exe .
~~~

Sous Linux, les mêmes sources permettent de tester et de compiler pour Windows

~~~sh
npm ci
npm run build
go test ./...
go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o Relais.exe .
~~~

Le test facultatif de l’interface se lance sous Linux avec Python, Playwright et Chromium installés, après compilation de l’interface.

~~~sh
CHROMIUM=/usr/bin/chromium python tests/interface.py
~~~

## Distribution autonome Windows x64

Depuis une copie propre de la branche main, lancer `npm ci` puis `node release.mjs`. Le programme crée `package/Relais.exe` avec une archive de la branche main et des tags ainsi que la distribution officielle [MinGit 2.56.1.2](https://github.com/git-for-windows/git/releases/tag/v2.56.1.windows.2). Ce processus vérifie l’empreinte SHA-256 de MinGit avant compilation. Le répertoire package est exclu de Git.

Les licences de Git et de ses composants restent dans la distribution, sous %LOCALAPPDATA%\Relais\MinGit-2.56.1.2. Les [sources de Git pour Windows](https://github.com/git-for-windows/git/tree/v2.56.1.windows.2) sont disponibles auprès du projet. Les réglages Git du système sont inchangés.

La première ouverture inscrit les sources de Relais dans l’application, sans écraser un projet préexistant. L’historique inclus est celui de la compilation. Pour retrouver de nouvelles versions publiées par le premier PC, il faut relier le second au même dépôt privé et récupérer ses changements.

## Limites de la version 0.2

- Utiliser des projets Git ordinaires de confiance, avec une branche commune. La gestion des conflits, des sous-modules, de Git LFS et des branches avancées reste externe.
- Seules les adresses GitHub HTTPS standard sont proposées pour la synchronisation réelle. La confidentialité du dépôt doit être vérifiée dans GitHub. Relais ne crée pas de dépôt distant et ne contrôle pas sa visibilité.
- Enregistrer inclut tous les changements Git visibles. Le contrôle des noms sensibles est une précaution et ne vérifie pas le contenu. Par défaut les nouvelles initialisations et les clones excluent plusieurs fichiers locaux via .git/info/exclude. Les dépôts existants gardent leurs exclusions. Vérifier aussi l’historique avant le premier envoi.
- Les versions créées par Relais utilisent le nom du poste comme auteur et relais@localhost. L’interface présente les 80 derniers commits par projet. La restauration concerne tout le projet. Les autres versions restent accessibles dans Git.
- Pas de sauvegarde indépendante automatisée, de synchronisation en arrière-plan après fermeture, de connexion Codex automatique ni de signature Windows dans cette version.
- Les tests automatisés utilisent des dépôts locaux et Chromium sous Linux. Valider le parcours Windows avec Git Credential Manager et un dépôt privé de test avant utilisation quotidienne.
