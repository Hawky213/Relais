import { useState } from "react";
import { Copy, Check } from "lucide-react";

export const policy =
  "Sur mes deux PC, pour chaque projet de programmation, vérifie son inscription dans Relais dès le début et inscris-le si nécessaire (Relais.exe --enregistrer suivi du chemin absolu du dossier). Vérifie la branche et récupère les changements du dépôt privé associé avant de modifier le code si le dossier est propre et sans divergence. Sollicite Claude Code comme sous-agent en parallèle dès que possible. Attribue des fichiers distincts à chaque agent, sans jamais éditer le même fichier pendant la tâche. Si Claude Code est indisponible, indique-le. À la fin, teste et enregistre les changements du projet dans Git en excluant secrets et travaux sans rapport. Envoie la version vers le dépôt privé déjà vérifié et autorisé, puis confirme sa présence à distance. Ne force jamais un envoi. Si une étape est impossible, précise ce qui reste local et ce qui est accessible depuis l’autre PC.";

export function Rule() {
  const [state, set] = useState("");
  async function copy() {
    try {
      await navigator.clipboard.writeText(policy);
      set("Copiée");
    } catch {
      set("Copie manuelle");
    }
  }
  return (
    <section className="rule">
      <h3>Règle pour les deux PC</h3>
      <p>
        Dans Codex, ouvre Paramètres → Personnalisation → Instructions
        personnalisées → Codex. Ajoute le texte à tes instructions existantes et
        enregistre.
      </p>
      <details open={state === "Copie manuelle" || undefined}>
        <summary>Lire la règle</summary>
        <p tabIndex={0}>{policy}</p>
      </details>
      <button type="button" onClick={copy}>
        {state === "Copiée" ? <Check /> : <Copy />}
        {state || "Copier la règle"}
      </button>
    </section>
  );
}
