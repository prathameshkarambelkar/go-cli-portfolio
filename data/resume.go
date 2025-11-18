package data

type Resume struct {
	Name         string
	Title        string
	Intro        string
	Education    []Education
	Links        []Link
	Skills       Skills
	Achievements []string
	Experience   []Experience
	Projects     []Project
}

type Education struct {
	Degree      string
	Institution string
	Location    string
	Year        string
	Score       string
}

type Link struct {
	Title string
	Url   string
}

type Skills struct {
	Languages    []string
	Technologies []string
	Other        []string
}

type Experience struct {
	Role     string
	Company  string
	Duration string
	Details  []string
}

type Project struct {
	Name        string
	TechStack   string
	Description []string
}

func GetResume() Resume {
	return Resume{
		Name:  "Prathamesh Karambelkar",
		Title: "dev@prathameshk.com | Portfolio",
		Intro: "I try to solve problems using tech. I'm curious and enjoy discussing new technologies.\nI have experience in building robust, and production-quality software.",
		Education: []Education{
			{
				Degree:      "Bachelor of Engineering - Computer Engineering",
				Institution: "A.C. Patil College Of Engineering",
				Location:    "Navi Mumbai, India",
				Year:        "2020-2024",
				Score:       "CGPA - 8.9/10.0",
			},
		},
		Links: []Link{
			{Title: "Blog", Url: "blogs.prathameshk.com"},
			{Title: "Github", Url: "github.com/prathameshkarambelkar"},
			{Title: "Linkedin", Url: "linkedin.com/in/PrathameshKarambelkar"},
			{Title: "X", Url: "x.com/devkatekar"},
		},
		Skills: Skills{
			Languages: []string{"Javascript", "Java", "Typescript", "PHP"},
			Technologies: []string{
				"HTML", "CSS", "React", "Next.js", "React Native(Bare + Expo)",
				"Node.js (Express.js)", "Git", "Figma", "Firebase", "Zustand",
				"Tailwind CSS", "AWS", "Prisma", "Supabase",
			},
			Other: []string{"Problem Solving", "Leadership", "Public Speaking", "Strategic Thinking"},
		},
		Achievements: []string{
			"Led an Android App Development workshop in college for 40+ students.",
			"Vice - Technical Secretary (2023-2024)(A.C Patil College Of Engineering).",
			"Core Team Member at various events held across Mumbai (Google Developer Group, Elastic User Group, etc).",
			"Achieved a rank in top 10 teams among 50 teams at Tsec Codestorm Hackathon.",
		},
		Experience: []Experience{
			{
				Role:     "SDE -1",
				Company:  "Pure Billion Technologies",
				Duration: "AUGUST 2024 - PRESENT",
				Details: []string{
					"Developed a Next.js web application integrated into a mobile WebView and a separate admin dashboard to track daily attendance of children during the Paryushan festival (1,500+ daily users).",
					"Migrated a high-traffic WordPress website to Next.js, ensuring SEO optimization, improved performance, and zero data loss during the migration to Azure servers.",
					"Built a dynamic admin panel for homepage and content customization, including role-based access controls and secured APIs for appointment, doctor, and patient management.",
					"Integrated Calendly webhooks to automate and streamline doctor-patient appointment workflows.",
					"Contributed to a legacy PHP project (Moodle LMS), learning the system’s DB structure and architecture from scratch to implement custom features and enhancements.",
					"Managed production and development Moodle servers hosted on Azure VM instances, including infrastructure setup, backup, and logging systems.",
					"Developed a custom AI-powered performance report system for students and teachers inside Moodle using PHP and MySQL.",
					"Acted as a technical liaison with clients, gathering requirements, providing solutions, and resolving support queries efficiently.",
					"Contributed to a large-scale multi-schema SaaS project (multi-tenant architecture), collaborating across multiple frontend and shared-feature repositories.",
					"Designed and implemented a robust image ingestion pipeline to fetch, store, and manage image assets efficiently across schemas.",
					"Integrated and maintained synchronization with an external API, building cron jobs to ensure real-time updates and a seamless user experience.",
					"Performed data engineering tasks, including migration and transformation of legacy datasets to match current DB schema and identifying spatial anomalies in geolocation data.",
					"Led website accessibility improvements from scratch, integrating axe-core and developing a pre-push Git hook to enforce WCAG compliance per government standards.",
				},
			},
			{
				Role:     "Frontend Developer Intern",
				Company:  "Chalak",
				Duration: "APRIL 2023 - SEPTEMBER 2023",
				Details: []string{
					"Led full development of three major projects as sole frontend intern, including a multilingual landing page with AI chatbot, an admin dashboard, and a feature-rich React Native Mama app.",
				},
			},
			{
				Role:     "React Native Developer Intern",
				Company:  "Coobi",
				Duration: "DECEMBER 2023 - MARCH 2024",
				Details: []string{
					"Developed custom Android bridge module and heart rate detector in Java; built modules like psychoeducation and journaling from scratch; implemented graphs using Victory and Vision Camera; resolved UI issues across screen sizes.",
				},
			},
		},
		Projects: []Project{
			{
				Name:      "Dronebuddy Chatbot Backend",
				TechStack: "ExpressJs, AWS, Langchain, OpenAi, Pinecone",
				Description: []string{
					"Built a chatbot backend using OpenAI and LangChain for drone maintenance and repairs.",
					"Deployed on AWS EC2(Ubuntu) with HTTPS for secure communication.",
					"Integrated Pinecone to store vector embeddings.",
				},
			},
			{
				Name:      "Mama App",
				TechStack: "React Native, Typescript | Play Store",
				Description: []string{
					"Secure OTP-based login system for user authentication with multilingual support for global accessibility.",
					"Implemented a user-friendly drone booking system with booking management features.",
					"AI-powered voice command chatbot enhancing user interaction.",
					"Real-time Mandi Prices, News and Weather updates for any location.",
				},
			},
			{
				Name:      "Mama Admin Dashboard",
				TechStack: "Next.js , TailwindCSS, Typescript, Zustand",
				Description: []string{
					"Developed an efficient and user-friendly admin dashboard for managing Drone Service Booking.",
					"Implemented CRUD features for booking orders - streamlining the booking process, products - specifically fertilizers required for drone spraying, optimizing inventory control.",
				},
			},
		},
	}
}
