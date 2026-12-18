#import "template/main.typ": project, notice-ia, todo

#show: project.with(
  // Informations de base
  title: "Ship-Tac-Toe",
  subtitle: "Rapport de projet",
  // Pour un seul auteur, garder la virgule à la fin ("Prénom Nom",)
  authors: ("Axel Roulin", "Timothée Sgroi"), 
  date: datetime.today(),
  cours: "Programation élégante en Go",
  version: "v1.0",
  repo : "https://github.com/Timetheos37/Ship-Tac-Toe/tree/main",
  classe: "I3-RS-p",
  
  // Thème et mise en page
  cover: true,              // Page de garde
  heia: true,               // Theme HEIA-FR (false pour défaut)
  
  // Tables automatiques
  toc: true,                // Table des matières
)

= Introduction
BlaBla

= Questions

= Conclusion
Blabla 

